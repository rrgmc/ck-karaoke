package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	corePackage  = "com.rrgmc.ckkaraoke.core"
	kotlinFolder = android + "/main/kotlin/com/rrgmc/ckkaraoke/core"
)

// kotlinWords cannot be a name without quotes around it.
var kotlinWords = strings.Fields(`as break class continue do else false for fun if in interface is null object package
	return super this throw true try typealias typeof val var when while`)

func kotlinQuoted(name string) string {
	if slices.Contains(kotlinWords, name) {
		return "`" + name + "`"
	}
	return name
}

func kotlinName(json string) string { return camel(json, "Id") }

func kotlinEntry(value string) string { return strings.ToUpper(strings.Join(splitWords(value), "_")) }

func addKotlin(files fileSet, a *api) {
	names := a.typeNames(kotlinEntry)
	var b strings.Builder
	fmt.Fprintf(&b, `// %s from the Go types of the packages session and flows. Do not edit it.

package %s

import androidx.compose.runtime.Immutable
import org.json.JSONArray
import org.json.JSONObject
`, written, corePackage)
	for _, t := range a.types {
		b.WriteString("\n")
		switch t.kind {
		case enum:
			kotlinEnum(&b, t, names)
		case union:
			kotlinUnion(&b, t, names)
		default:
			kotlinRecord(&b, t, names)
		}
	}
	files.text(kotlinFolder+"/Records.kt", b.String())

	b.Reset()
	names = a.docNames(kotlinEntry)
	fmt.Fprintf(&b, `// %s from the Go methods of session.Session. Do not edit it.

package %s

import org.json.JSONArray
import org.json.JSONObject

/** The steps of an open [Session]. Each that fails throws a [SessionException]. */
abstract class SessionSteps internal constructor() {
    /** Runs a step away from the calling thread, and answers with its result. */
    internal abstract suspend fun call(step: String, values: JSONObject): Any?

    /** Runs a step that never waits. The answer is null when the session is closed. */
    internal abstract fun callNow(step: String, values: JSONObject): Any?
`, written, corePackage)
	for _, s := range a.steps {
		if !s.free {
			b.WriteString("\n")
			kotlinStep(&b, "    ", s, names)
		}
	}
	b.WriteString("}\n")
	for _, s := range a.steps {
		if s.free {
			b.WriteString("\n")
			kotlinStep(&b, "", s, names)
		}
	}
	files.text(kotlinFolder+"/Steps.kt", b.String())
}

func kotlinDoc(b *strings.Builder, indent, doc string, names map[string]string) {
	lines := comment(doc, 104-len(indent), names)
	switch len(lines) {
	case 0:
	case 1:
		fmt.Fprintf(b, "%s/** %s */\n", indent, lines[0])
	default:
		fmt.Fprintf(b, "%s/**\n", indent)
		for _, line := range lines {
			b.WriteString(strings.TrimRight(indent+" * "+line, " ") + "\n")
		}
		fmt.Fprintf(b, "%s */\n", indent)
	}
}

func kotlinType(t typeRef) string {
	switch t.kind {
	case refInt:
		return "Int"
	case refBool:
		return "Boolean"
	case refNamed:
		return t.item.name
	case refList:
		return "List<" + kotlinType(*t.elem) + ">"
	case refOptional:
		return kotlinType(*t.elem) + "?"
	case refWords:
		return "Map<String, String>"
	}
	return "String"
}

// kotlinEmpty is Go's zero value of a type.
func kotlinEmpty(t typeRef) string {
	switch t.kind {
	case refInt:
		return "0"
	case refBool:
		return "false"
	case refNamed:
		if t.item.kind == enum {
			return t.item.name + ".UNSET"
		}
		return t.item.name + "()"
	case refList:
		return "emptyList()"
	case refOptional:
		return "null"
	case refWords:
		return "emptyMap()"
	}
	return `""`
}

// kotlinRead reads a value out of `from`, which is json with the name of a field
// or an array with an index.
func kotlinRead(t typeRef, from, key string) string {
	get := func(what string) string {
		if from == "" {
			return fmt.Sprintf("get%s(%s)", what, key)
		}
		return fmt.Sprintf("%s.get%s(%s)", from, what, key)
	}
	switch t.kind {
	case refInt:
		return get("Int")
	case refBool:
		return get("Boolean")
	case refNamed:
		if t.item.kind == enum {
			return fmt.Sprintf("%s.of(%s)", t.item.name, get("String"))
		}
		return fmt.Sprintf("%s(%s)", t.item.name, get("JSONObject"))
	case refList:
		return fmt.Sprintf("%s.list(%s) { %s }", from, key, kotlinRead(*t.elem, "", "it"))
	case refOptional:
		return fmt.Sprintf("if (%s.isNull(%s)) null else %s", from, key, kotlinRead(*t.elem, from, key))
	case refWords:
		return fmt.Sprintf("%s.texts(%s)", from, key)
	}
	return get("String")
}

// kotlinWrite is the value of name in a message.
func kotlinWrite(t typeRef, name string) string {
	switch t.kind {
	case refNamed:
		if t.item.kind == enum {
			return name + ".raw"
		}
		return name + ".toJson()"
	case refList:
		if t.elem.kind == refNamed {
			return fmt.Sprintf("JSONArray(%s.map { %s })", name, kotlinWrite(*t.elem, "it"))
		}
		return "JSONArray(" + name + ")"
	case refOptional:
		if t.elem.kind == refNamed {
			return strings.Replace(kotlinWrite(*t.elem, name), ".", "?.", 1)
		}
	case refWords:
		return "JSONObject(" + name + ")"
	}
	return name
}

func kotlinRecord(b *strings.Builder, t *apiType, names map[string]string) {
	names = fieldNames(names, t, kotlinName)
	kotlinDoc(b, "", t.doc, names)
	fmt.Fprintf(b, "@Immutable\ndata class %s(\n", t.name)
	for _, f := range t.fields {
		kotlinDoc(b, "    ", f.doc, names)
		fmt.Fprintf(b, "    val %s: %s = %s,\n", kotlinQuoted(kotlinName(f.json)), kotlinType(f.typ), kotlinEmpty(f.typ))
	}
	b.WriteString(") {\n    internal constructor(json: JSONObject) : this(\n")
	for _, f := range t.fields {
		fmt.Fprintf(b, "        %s = %s,\n", kotlinQuoted(kotlinName(f.json)), kotlinRead(f.typ, "json", fmt.Sprintf("%q", f.json)))
	}
	b.WriteString("    )\n")
	if t.sent {
		b.WriteString("\n    internal fun toJson(): JSONObject = JSONObject()\n")
		for _, f := range t.fields {
			fmt.Fprintf(b, "        .put(%q, %s)\n", f.json, kotlinWrite(f.typ, kotlinQuoted(kotlinName(f.json))))
		}
	}
	b.WriteString("}\n")
}

func kotlinEnum(b *strings.Builder, t *apiType, names map[string]string) {
	kotlinDoc(b, "", t.doc, names)
	fmt.Fprintf(b, "enum class %s(val raw: String) {\n", t.name)
	for _, c := range t.cases {
		kotlinDoc(b, "    ", c.doc, names)
		fmt.Fprintf(b, "    %s(%q),\n", kotlinEntry(c.value), c.value)
	}
	b.WriteString(`
    /** Nothing was said: an empty text in Go. */
    UNSET(""),

    /** A value that this app does not know. */
    UNKNOWN("unknown");

    internal companion object {
`)
	fmt.Fprintf(b, "        fun of(raw: String): %s = entries.firstOrNull { it.raw == raw } ?: UNKNOWN\n    }\n}\n", t.name)
}

func kotlinUnion(b *strings.Builder, t *apiType, names map[string]string) {
	kotlinDoc(b, "", unionDoc, nil)
	fmt.Fprintf(b, "@Immutable\nsealed interface %s {\n", t.name)
	for _, f := range t.fields {
		kotlinDoc(b, "    ", f.doc, names)
		// The whole name, because the cases are called like the records.
		fmt.Fprintf(b, "    data class %s(val %s: %s.%s) : %s\n\n", upperFirst(kotlinName(f.json)), kotlinName(f.json),
			corePackage, kotlinType(*f.typ.elem), t.name)
	}
	b.WriteString("    /** A kind that this app does not know. */\n")
	fmt.Fprintf(b, "    data class Unknown(val %s: String) : %s\n\n", updateKind, t.name)
	fmt.Fprintf(b, "    companion object {\n        internal fun of(json: JSONObject): %s = when (val %s = json.getString(%q)) {\n",
		t.name, updateKind, updateKind)
	for _, f := range t.fields {
		fmt.Fprintf(b, "            %q -> %s(%s.%s)\n", f.json, upperFirst(kotlinName(f.json)),
			corePackage, kotlinRead(*f.typ.elem, "json", fmt.Sprintf("%q", f.json)))
	}
	fmt.Fprintf(b, "            else -> Unknown(%s)\n        }\n    }\n}\n", updateKind)
}

func kotlinStep(b *strings.Builder, indent string, s apiStep, names map[string]string) {
	kotlinDoc(b, indent, s.doc, names)
	var params []string
	values := "JSONObject()"
	for _, v := range s.values {
		name := kotlinQuoted(kotlinName(v.json))
		param := name + ": " + kotlinType(v.typ)
		if slices.Contains(optional, v.json) {
			param += " = " + kotlinEmpty(v.typ)
		}
		params = append(params, param)
		values += fmt.Sprintf(".put(%q, %s)", v.json, kotlinWrite(v.typ, name))
	}
	head := fmt.Sprintf("fun %s(%s)", s.name(), strings.Join(params, ", "))
	run := "callNow"
	if s.free {
		run = "callFree"
	}
	if !s.atOnce() {
		head, run = "suspend "+head, "call"
	}
	call := fmt.Sprintf("%s(%q, %s)", run, s.name(), values)
	if s.result == nil {
		fmt.Fprintf(b, "%s%s {\n%s    %s\n%s}\n", indent, head, indent, call, indent)
		return
	}
	named := s.result.kind == refNamed
	fmt.Fprintf(b, "%s%s: %s =\n%s    ", indent, head, kotlinType(*s.result), indent)
	switch {
	case named && !s.atOnce():
		fmt.Fprintf(b, "%s(%s as JSONObject)\n", s.result.item.name, call)
	case named:
		// It fails only once the session is closed.
		fmt.Fprintf(b, "(%s as JSONObject?)?.let(::%s) ?: %s\n", call, s.result.item.name, kotlinEmpty(*s.result))
	case s.atOnce():
		fmt.Fprintf(b, "%s as %s? ?: %s\n", call, kotlinType(*s.result), kotlinEmpty(*s.result))
	default:
		fmt.Fprintf(b, "%s as %s\n", call, kotlinType(*s.result))
	}
}
