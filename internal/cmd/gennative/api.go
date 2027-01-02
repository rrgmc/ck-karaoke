package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// What the Swift and Kotlin apps can call, and the types that go across. Both
// are read from the Go source of the packages session and flows, so nothing has
// to be written twice.
const (
	module         = "github.com/rrgmc/ck-karaoke"
	sessionPackage = module + "/session"
	flowsPackage   = module + "/flows"
)

// notSteps are the methods of Session that no step runs, each with what has its
// place. Any other method becomes one.
var notSteps = map[string]string{
	"Close": "CKClose",
	"Next":  "CKNext",
}

// freeFunctions are the functions of package session that need no open session.
var freeFunctions = []string{"WordsFor"}

// renamed are the types with a name that says too little in an app, or that
// Swift, Kotlin or the app itself has already.
var renamed = map[string]string{
	sessionPackage + ".Options": "SessionOptions",
	flowsPackage + ".Settings":  "SettingsState",
	sessionPackage + ".Words":   "WordTable",
	flowsPackage + ".Error":     "SessionError",
	flowsPackage + ".Picker":    "FolderChoices",
}

// optional are the values that many calls leave out.
var optional = []string{"amount", "mic", "id", "value"}

// The type whose fields are its cases, and the field that names the one in use.
const (
	updateType = sessionPackage + ".Update"
	updateKind = "kind"
)

// api is everything that the apps see.
type api struct {
	// types are the records and the enums, in the order of their names.
	types []*apiType
	// steps are the methods of Session in the order of the source, and then the
	// free functions.
	steps []apiStep
}

type typeKind int

const (
	record typeKind = iota
	enum
	// union is Update.
	union
	// failure is the error type.
	failure
)

// apiType is a struct or a string type with constants.
type apiType struct {
	name string
	doc  string
	kind typeKind
	// fields are a struct's, those of embedded structs among them.
	fields []apiField
	// cases are an enum's.
	cases []apiCase
	// sent is set when an app passes it in a call.
	sent bool
}

type apiField struct {
	// goName is the name that the comments use.
	goName string
	// json is the name in the message.
	json string
	doc  string
	typ  typeRef
}

type apiCase struct {
	goName string
	value  string
	doc    string
}

// typeRef is the type of a field, of a value or of a result.
type typeRef struct {
	kind refKind
	// item is the type's name for a named one, and elem what a list or an
	// optional holds.
	item *apiType
	elem *typeRef
}

type refKind int

const (
	refString refKind = iota
	refInt
	refBool
	refNamed
	refList
	refOptional
	// refWords is a table from text to text.
	refWords
)

type apiStep struct {
	goName string
	doc    string
	values []apiField
	// result is nil for a step without one.
	result *typeRef
	// fails is set when it can return an error.
	fails bool
	// waits is set when it takes a context. Any other step that cannot fail
	// answers at once.
	waits bool
	// free is set for a function that needs no session.
	free bool
	// goTypes are the types of the values in Go.
	goTypes []string
}

func (s apiStep) name() string { return lowerFirst(s.goName) }

// atOnce reports whether the apps may call it from any thread, also the main one.
func (s apiStep) atOnce() bool { return !s.waits && !s.fails }

// readAPI reads the packages below root.
func readAPI(root string) (*api, error) {
	r := &reader{
		fset: token.NewFileSet(), docs: map[string]*packageDocs{}, types: map[string]*apiType{},
		out: &api{},
	}
	packages, err := list(root, sessionPackage, flowsPackage)
	if err != nil {
		return nil, err
	}
	r.packages = packages
	r.importer = importer.ForCompiler(r.fset, "gc", func(path string) (io.ReadCloser, error) {
		p, ok := packages[path]
		if !ok || p.Export == "" {
			return nil, fmt.Errorf("no export data for %s", path)
		}
		return os.Open(p.Export)
	})
	if err := r.read(); err != nil {
		return nil, err
	}
	return r.out, nil
}

// goPackage is what `go list` says of a package.
type goPackage struct {
	ImportPath string
	Dir        string
	Export     string
	GoFiles    []string
}

// list asks the go command for the packages and all that they import, compiled.
// This is how the type checker gets its imports without another module.
func list(root string, paths ...string) (map[string]goPackage, error) {
	args := append([]string{"list", "-export", "-deps", "-json=ImportPath,Dir,Export,GoFiles"}, paths...)
	cmd := exec.Command("go", args...)
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %w\n%s", err, &stderr)
	}
	found := map[string]goPackage{}
	d := json.NewDecoder(bytes.NewReader(out))
	for {
		var p goPackage
		if err := d.Decode(&p); errors.Is(err, io.EOF) {
			return found, nil
		} else if err != nil {
			return nil, fmt.Errorf("go list: %w", err)
		}
		found[p.ImportPath] = p
	}
}

type reader struct {
	fset     *token.FileSet
	importer types.Importer
	packages map[string]goPackage
	docs     map[string]*packageDocs
	// types are the ones found so far, by package and name in Go.
	types map[string]*apiType
	out   *api
}

func (r *reader) read() error {
	pkg, err := r.importer.Import(sessionPackage)
	if err != nil {
		return err
	}
	docs, err := r.docsOf(sessionPackage)
	if err != nil {
		return err
	}
	named, ok := pkg.Scope().Lookup("Session").(*types.TypeName)
	if !ok {
		return errors.New("package session has no type Session")
	}
	methods := types.NewMethodSet(types.NewPointer(named.Type()))
	found := map[string]*types.Signature{}
	for i := range methods.Len() {
		if f := methods.At(i).Obj(); f.Exported() {
			found[f.Name()] = f.Type().(*types.Signature)
		}
	}
	for name := range notSteps {
		if found[name] == nil {
			return fmt.Errorf("Session has no method %s", name)
		}
		delete(found, name)
	}
	// Update is not in the signature of any step.
	if err := r.follow(pkg, "Update", false); err != nil {
		return err
	}
	if err := r.follow(pkg, "Options", true); err != nil {
		return err
	}
	for _, name := range docs.methods["Session"] {
		signature := found[name]
		if signature == nil {
			continue
		}
		delete(found, name)
		if err := r.step(name, docs.text["Session."+name], signature, false); err != nil {
			return err
		}
	}
	if len(found) > 0 {
		return fmt.Errorf("the source of Session lacks %d of its methods", len(found))
	}
	for _, name := range freeFunctions {
		f, ok := pkg.Scope().Lookup(name).(*types.Func)
		if !ok {
			return fmt.Errorf("package session has no function %s", name)
		}
		if err := r.step(name, docs.text[name], f.Type().(*types.Signature), true); err != nil {
			return err
		}
	}
	return r.finish()
}

func (r *reader) follow(pkg *types.Package, name string, sent bool) error {
	obj := pkg.Scope().Lookup(name)
	if obj == nil {
		return fmt.Errorf("package %s has no type %s", pkg.Name(), name)
	}
	_, err := r.ref(obj.Type(), sent)
	return err
}

func (r *reader) step(name, doc string, signature *types.Signature, free bool) error {
	s := apiStep{goName: name, doc: doc, free: free}
	for i := range signature.Params().Len() {
		p := signature.Params().At(i)
		if p.Type().String() == "context.Context" {
			s.waits = true
			continue
		}
		ref, err := r.ref(p.Type(), true)
		if err != nil {
			return fmt.Errorf("%s: %s: %w", name, p.Name(), err)
		}
		s.values = append(s.values, apiField{goName: p.Name(), json: p.Name(), typ: ref})
		s.goTypes = append(s.goTypes, types.TypeString(p.Type(), (*types.Package).Name))
	}
	results := signature.Results()
	for i := range results.Len() {
		t := results.At(i).Type()
		if t.String() == "error" {
			s.fails = true
			continue
		}
		if s.result != nil {
			return fmt.Errorf("%s has two results", name)
		}
		ref, err := r.ref(t, false)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		s.result = &ref
	}
	r.out.steps = append(r.out.steps, s)
	return nil
}

// ref turns a Go type into one of the messages, and remembers a named one. sent
// is set for a type on its way into Go.
func (r *reader) ref(t types.Type, sent bool) (typeRef, error) {
	switch t := types.Unalias(t).(type) {
	case *types.Basic:
		switch t.Kind() {
		case types.String:
			return typeRef{kind: refString}, nil
		case types.Int:
			return typeRef{kind: refInt}, nil
		case types.Bool:
			return typeRef{kind: refBool}, nil
		}
	case *types.Pointer:
		elem, err := r.ref(t.Elem(), sent)
		return typeRef{kind: refOptional, elem: &elem}, err
	case *types.Slice:
		elem, err := r.ref(t.Elem(), sent)
		return typeRef{kind: refList, elem: &elem}, err
	case *types.Map:
		if t.Key().String() == "string" && t.Elem().String() == "string" {
			return typeRef{kind: refWords}, nil
		}
	case *types.Named:
		item, err := r.named(t, sent)
		return typeRef{kind: refNamed, item: item}, err
	}
	return typeRef{}, fmt.Errorf("the type %s cannot go to an app", t)
}

func (r *reader) named(t *types.Named, sent bool) (*apiType, error) {
	obj := t.Obj()
	key := obj.Pkg().Path() + "." + obj.Name()
	known, ok := r.types[key]
	if ok && (known.sent || !sent) {
		return known, nil
	}
	docs, err := r.docsOf(obj.Pkg().Path())
	if err != nil {
		return nil, err
	}
	if !ok {
		known = &apiType{name: nameOf(obj), doc: docs.text[obj.Name()]}
		r.types[key] = known
	}
	// Again for a type that is sent after all, because then its fields are too.
	known.sent = known.sent || sent
	switch u := t.Underlying().(type) {
	case *types.Basic:
		known.kind = enum
		// As an import of another package, it has only the names used there.
		whole, err := r.importer.Import(obj.Pkg().Path())
		if err != nil {
			return nil, err
		}
		known.cases = docs.constants(whole, t)
		if u.Kind() != types.String || len(known.cases) == 0 {
			return nil, fmt.Errorf("%s has no constants with a text", key)
		}
	case *types.Struct:
		known.kind = record
		if key == updateType {
			known.kind = union
		}
		if known.name == renamed[flowsPackage+".Error"] {
			known.kind = failure
		}
		if known.fields, err = r.fields(t, u, sent); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("the type %s cannot go to an app", key)
	}
	return known, nil
}

// fields lists a struct's as encoding/json writes them: those of an embedded
// struct stand among the others, and a field outside hides one inside.
func (r *reader) fields(t *types.Named, s *types.Struct, sent bool) ([]apiField, error) {
	owner := t.Obj()
	docs, err := r.docsOf(owner.Pkg().Path())
	if err != nil {
		return nil, err
	}
	own := map[string]bool{}
	for i := range s.NumFields() {
		if name := jsonName(s, i); name != "" {
			own[name] = true
		}
	}
	var out []apiField
	for i := range s.NumFields() {
		f := s.Field(i)
		if f.Embedded() {
			inner, ok := f.Type().(*types.Named)
			if !ok {
				return nil, fmt.Errorf("%s embeds %s", owner.Name(), f.Type())
			}
			body, ok := inner.Underlying().(*types.Struct)
			if !ok {
				return nil, fmt.Errorf("%s embeds %s", owner.Name(), f.Type())
			}
			fields, err := r.fields(inner, body, sent)
			if err != nil {
				return nil, err
			}
			for _, field := range fields {
				if !own[field.json] {
					out = append(out, field)
				}
			}
			continue
		}
		name := jsonName(s, i)
		if name == "" {
			continue
		}
		ref, err := r.ref(f.Type(), sent)
		if err != nil {
			return nil, fmt.Errorf("%s.%s: %w", owner.Name(), f.Name(), err)
		}
		out = append(out, apiField{goName: f.Name(), json: name, doc: docs.text[owner.Name()+"."+f.Name()], typ: ref})
	}
	seen := map[string]bool{}
	for _, f := range out {
		if seen[f.json] {
			return nil, fmt.Errorf("%s has two fields called %s", owner.Name(), f.json)
		}
		seen[f.json] = true
	}
	return out, nil
}

var jsonTag = regexp.MustCompile(`json:"([^",]*)`)

// jsonName is a field's name in the message, or empty for one that stays in Go.
func jsonName(s *types.Struct, i int) string {
	f := s.Field(i)
	if !f.Exported() || f.Embedded() {
		return ""
	}
	match := jsonTag.FindStringSubmatch(s.Tag(i))
	switch {
	case match == nil || match[1] == "":
		return f.Name()
	case match[1] == "-":
		return ""
	}
	return match[1]
}

// nameOf is a type's name in the apps. Packages session and flows keep theirs.
// A type of another package has the package's before it, such as
// FavoritesFolder, because flows often has a longer one of the same name.
func nameOf(obj *types.TypeName) string {
	path := obj.Pkg().Path()
	if name, ok := renamed[path+"."+obj.Name()]; ok {
		return name
	}
	if path == sessionPackage || path == flowsPackage {
		return obj.Name()
	}
	return upperFirst(obj.Pkg().Name()) + obj.Name()
}

func (r *reader) finish() error {
	names := map[string]bool{}
	used := 0
	for key, t := range r.types {
		if t.kind == union {
			// Its cases say it.
			t.fields = slices.DeleteFunc(t.fields, func(f apiField) bool { return f.json == updateKind })
			for _, f := range t.fields {
				if f.typ.kind != refOptional {
					return fmt.Errorf("%s.%s is no pointer", t.name, f.goName)
				}
			}
		}
		if key == sessionPackage+".Kind" {
			continue
		}
		if _, ok := renamed[key]; ok {
			used++
		}
		if names[t.name] {
			return fmt.Errorf("two types are called %s", t.name)
		}
		names[t.name] = true
		r.out.types = append(r.out.types, t)
	}
	if used != len(renamed) {
		return errors.New("renamed has a type that no app sees")
	}
	slices.SortFunc(r.out.types, func(a, b *apiType) int { return strings.Compare(a.name, b.name) })
	return r.kinds()
}

// kinds checks that each kind of update names a field.
func (r *reader) kinds() error {
	kind, update := r.types[sessionPackage+".Kind"], r.types[updateType]
	if kind == nil {
		return errors.New("Update has no Kind")
	}
	var values, fields []string
	for _, c := range kind.cases {
		values = append(values, c.value)
	}
	for _, f := range update.fields {
		fields = append(fields, f.json)
	}
	slices.Sort(values)
	slices.Sort(fields)
	if !slices.Equal(values, fields) {
		return fmt.Errorf("the kinds %v are not the fields %v of Update", values, fields)
	}
	return nil
}

// packageDocs are the comments of one package, and the order of its names, which
// the compiled package does not have.
type packageDocs struct {
	// text is by name: "Session", "Session.Browse" for a method or a field.
	text map[string]string
	// methods are by type, in the order of the files and the source.
	methods map[string][]string
	// consts are the constants in the order of the source.
	consts []string
}

func (r *reader) docsOf(path string) (*packageDocs, error) {
	if d, ok := r.docs[path]; ok {
		return d, nil
	}
	p, ok := r.packages[path]
	if !ok {
		return nil, fmt.Errorf("go list did not find %s", path)
	}
	d := &packageDocs{text: map[string]string{}, methods: map[string][]string{}}
	for _, name := range p.GoFiles {
		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(p.Dir, name), nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		for _, decl := range file.Decls {
			d.add(decl)
		}
	}
	r.docs[path] = d
	return d, nil
}

func (d *packageDocs) add(decl ast.Decl) {
	switch decl := decl.(type) {
	case *ast.FuncDecl:
		name := decl.Name.Name
		if decl.Recv != nil {
			t := decl.Recv.List[0].Type
			if star, ok := t.(*ast.StarExpr); ok {
				t = star.X
			}
			owner, ok := t.(*ast.Ident)
			if !ok {
				return
			}
			d.methods[owner.Name] = append(d.methods[owner.Name], name)
			name = owner.Name + "." + name
		}
		d.text[name] = decl.Doc.Text()
	case *ast.GenDecl:
		for _, spec := range decl.Specs {
			switch spec := spec.(type) {
			case *ast.TypeSpec:
				doc := spec.Doc
				if doc == nil {
					doc = decl.Doc
				}
				d.text[spec.Name.Name] = doc.Text()
				if s, ok := spec.Type.(*ast.StructType); ok {
					for _, f := range s.Fields.List {
						for _, n := range f.Names {
							d.text[spec.Name.Name+"."+n.Name] = f.Doc.Text()
						}
					}
				}
			case *ast.ValueSpec:
				if decl.Tok == token.CONST {
					for _, n := range spec.Names {
						d.consts = append(d.consts, n.Name)
						d.text[n.Name] = spec.Doc.Text()
					}
				}
			}
		}
	}
}

// constants are the ones of a string type.
func (d *packageDocs) constants(pkg *types.Package, t types.Type) []apiCase {
	var out []apiCase
	for _, name := range d.consts {
		c, ok := pkg.Scope().Lookup(name).(*types.Const)
		if !ok || !types.Identical(c.Type(), t) || c.Val().Kind() != constant.String {
			continue
		}
		out = append(out, apiCase{goName: name, value: constant.StringVal(c.Val()), doc: d.text[name]})
	}
	return out
}

// splitWords splits song_id, songID and not-a-song-list into their words.
func splitWords(name string) []string {
	var out []string
	var word []rune
	runes := []rune(name)
	end := func() {
		if len(word) > 0 {
			out = append(out, string(word))
			word = nil
		}
	}
	for i, c := range runes {
		if c == '_' || c == '-' {
			end()
			continue
		}
		if unicode.IsUpper(c) && i > 0 && !unicode.IsUpper(runes[i-1]) {
			end()
		}
		word = append(word, unicode.ToLower(c))
	}
	end()
	return out
}

// camel joins words as songID with "ID" for id, and as songId with "Id".
func camel(name, id string) string {
	var b strings.Builder
	for i, w := range splitWords(name) {
		switch {
		case i == 0:
			b.WriteString(w)
		case w == "id":
			b.WriteString(id)
		default:
			b.WriteString(upperFirst(w))
		}
	}
	return b.String()
}

func lowerFirst(s string) string { return strings.ToLower(s[:1]) + s[1:] }
func upperFirst(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

// comment makes the lines of a comment from a Go one. names are the Go names in
// it with what they are called in the app.
func comment(doc string, width int, names map[string]string) []string {
	var out []string
	for i, paragraph := range strings.Split(strings.TrimSpace(rename(doc, names)), "\n\n") {
		if paragraph == "" {
			continue
		}
		if i > 0 {
			out = append(out, "")
		}
		line := ""
		for _, word := range strings.Fields(paragraph) {
			if line != "" && len(line)+1+len(word) > width {
				out = append(out, line)
				line = ""
			}
			if line != "" {
				line += " "
			}
			line += word
		}
		out = append(out, line)
	}
	return out
}

var (
	// goName also takes a whole flows.Flows.Browse, whose parts are then left as
	// they are.
	goName = regexp.MustCompile(`[A-Za-z][A-Za-z0-9]*(\.[A-Z][A-Za-z0-9]*)*`)
	// ordinary follows a word of plain English that only looks like a name, as in
	// "the Queue tab" or "a QR code".
	ordinary = regexp.MustCompile(`^\s+(screen|tab|button|code|servers|Remote)\b`)
)

func rename(doc string, names map[string]string) string {
	var b strings.Builder
	at := 0
	for _, found := range goName.FindAllStringIndex(doc, -1) {
		name, ok := names[doc[found[0]:found[1]]]
		if !ok || ordinary.MatchString(doc[found[1]:]) {
			continue
		}
		b.WriteString(doc[at:found[0]] + "`" + name + "`")
		at = found[1]
	}
	return b.String() + doc[at:]
}

// docNames are the Go names that a comment may hold, with the name of each in
// one language. Next has no method in an app: a comment that says it means the
// updates.
func (a *api) docNames(caseName func(string) string) map[string]string {
	names := map[string]string{"Next": "updates", "Open": "open", "Close": "close"}
	for _, t := range a.types {
		for _, c := range t.cases {
			names[c.goName] = t.name + "." + caseName(c.value)
		}
	}
	for _, s := range a.steps {
		names[s.goName] = s.name()
	}
	return names
}

// typeNames are the names for the comments of types. There, a name that a type
// shares with a step means the type.
func (a *api) typeNames(caseName func(string) string) map[string]string {
	names := a.docNames(caseName)
	for _, t := range a.types {
		delete(names, t.name)
	}
	for path, name := range renamed {
		names[path[strings.LastIndex(path, ".")+1:]] = name
	}
	return names
}

// fieldNames adds a type's own fields to the names, which come first.
func fieldNames(names map[string]string, t *apiType, fieldName func(string) string) map[string]string {
	out := maps.Clone(names)
	for _, f := range t.fields {
		out[f.goName] = fieldName(f.json)
	}
	return out
}
