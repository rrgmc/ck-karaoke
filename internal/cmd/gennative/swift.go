package main

import (
	"fmt"
	"slices"
	"strings"
)

const swiftFolder = apple + "/Core/Sources/CKCore/Generated"

// swiftWords cannot be a name without quotes around it.
var swiftWords = strings.Fields(`as associatedtype break case catch class continue default defer deinit do else enum
	extension fallthrough false fileprivate for func guard if import in init inout internal is let nil operator
	private protocol public repeat rethrows return self static struct subscript super switch throw throws true try
	typealias var where while`)

func swiftName(json string) string { return camel(json, "ID") }

func swiftQuoted(name string) string {
	if slices.Contains(swiftWords, name) {
		return "`" + name + "`"
	}
	return name
}

func addSwift(files fileSet, a *api) {
	names := a.typeNames(swiftName)
	var b strings.Builder
	fmt.Fprintf(&b, "// %s from the Go types of the packages session and flows. Do not edit it.\n", written)
	for _, t := range a.types {
		b.WriteString("\n")
		switch t.kind {
		case enum:
			swiftEnum(&b, t, names)
		case union:
			swiftUnion(&b, t, names)
		default:
			swiftRecord(&b, t, names)
		}
	}
	files.text(swiftFolder+"/Records.swift", b.String())

	b.Reset()
	names = a.docNames(swiftName)
	fmt.Fprintf(&b, "// %s from the Go methods of session.Session. Do not edit it.\n\nextension Session {\n", written)
	for i, s := range a.steps {
		if i > 0 {
			b.WriteString("\n")
		}
		swiftStep(&b, s, names)
	}
	b.WriteString("}\n")
	files.text(swiftFolder+"/Steps.swift", b.String())
}

func swiftDoc(b *strings.Builder, indent, doc string, names map[string]string) {
	for _, line := range comment(doc, 106-len(indent), names) {
		b.WriteString(strings.TrimRight(indent+"/// "+line, " ") + "\n")
	}
}

func swiftType(t typeRef) string {
	switch t.kind {
	case refInt:
		return "Int"
	case refBool:
		return "Bool"
	case refNamed:
		return t.item.name
	case refList:
		return "[" + swiftType(*t.elem) + "]"
	case refOptional:
		return swiftType(*t.elem) + "?"
	case refWords:
		return "[String: String]"
	}
	return "String"
}

// swiftEmpty is Go's zero value of a type.
func swiftEmpty(t typeRef) string {
	switch t.kind {
	case refInt:
		return "0"
	case refBool:
		return "false"
	case refNamed:
		if t.item.kind == enum {
			return ".unset"
		}
		return t.item.name + "()"
	case refList:
		return "[]"
	case refOptional:
		return "nil"
	case refWords:
		return "[:]"
	}
	return `""`
}

func swiftKeys(b *strings.Builder, fields []apiField, first ...string) {
	b.WriteString("    enum CodingKeys: String, CodingKey {\n")
	for _, name := range first {
		fmt.Fprintf(b, "        case %s\n", name)
	}
	for _, f := range fields {
		fmt.Fprintf(b, "        case %s", swiftQuoted(swiftName(f.json)))
		if swiftName(f.json) != f.json {
			fmt.Fprintf(b, " = %q", f.json)
		}
		b.WriteString("\n")
	}
	b.WriteString("    }\n")
}

func swiftRecord(b *strings.Builder, t *apiType, names map[string]string) {
	names = fieldNames(names, t, swiftName)
	conforms := "Codable, Hashable, Sendable"
	if t.kind == failure {
		conforms = "Error, " + conforms
	}
	swiftDoc(b, "", t.doc, names)
	fmt.Fprintf(b, "public struct %s: %s {\n", t.name, conforms)
	for _, f := range t.fields {
		swiftDoc(b, "    ", f.doc, names)
		fmt.Fprintf(b, "    public var %s: %s\n", swiftQuoted(swiftName(f.json)), swiftType(f.typ))
	}

	// Without this one, only the code of the module could make a value.
	b.WriteString("\n    public init(")
	for i, f := range t.fields {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(b, "\n        %s: %s = %s", swiftQuoted(swiftName(f.json)), swiftType(f.typ), swiftEmpty(f.typ))
	}
	b.WriteString("\n    ) {\n")
	for _, f := range t.fields {
		name := swiftQuoted(swiftName(f.json))
		fmt.Fprintf(b, "        self.%s = %s\n", name, name)
	}
	b.WriteString("    }\n\n")
	swiftKeys(b, t.fields)

	// Go writes null for a list that was never made.
	nulls := func(f apiField) bool { return f.typ.kind == refList || f.typ.kind == refWords }
	if slices.ContainsFunc(t.fields, nulls) {
		b.WriteString("\n    public init(from decoder: any Decoder) throws {\n" +
			"        let values = try decoder.container(keyedBy: CodingKeys.self)\n")
		for _, f := range t.fields {
			name, typ := swiftQuoted(swiftName(f.json)), f.typ
			decode, rest := "decode", ""
			switch {
			case nulls(f):
				decode, rest = "decodeIfPresent", " ?? "+swiftEmpty(typ)
			case typ.kind == refOptional:
				decode, typ = "decodeIfPresent", *typ.elem
			}
			fmt.Fprintf(b, "        %s = try values.%s(%s.self, forKey: .%s)%s\n", name, decode, swiftType(typ), name, rest)
		}
		b.WriteString("    }\n")
	}
	b.WriteString("}\n")
}

func swiftEnum(b *strings.Builder, t *apiType, names map[string]string) {
	swiftDoc(b, "", t.doc, names)
	fmt.Fprintf(b, "public enum %s: RawRepresentable, Codable, Hashable, Sendable {\n", t.name)
	for _, c := range t.cases {
		swiftDoc(b, "    ", c.doc, names)
		fmt.Fprintf(b, "    case %s\n", swiftQuoted(swiftName(c.value)))
	}
	b.WriteString("    /// Nothing was said: an empty text in Go.\n    case unset\n")
	b.WriteString("    /// A value that this app does not know.\n    case unknown(String)\n")
	b.WriteString("\n    public init(rawValue: String) {\n        switch rawValue {\n")
	for _, c := range t.cases {
		fmt.Fprintf(b, "        case %q: self = .%s\n", c.value, swiftName(c.value))
	}
	b.WriteString("        case \"\": self = .unset\n        default: self = .unknown(rawValue)\n        }\n    }\n")
	b.WriteString("\n    public var rawValue: String {\n        switch self {\n")
	for _, c := range t.cases {
		fmt.Fprintf(b, "        case .%s: %q\n", swiftName(c.value), c.value)
	}
	b.WriteString("        case .unset: \"\"\n        case .unknown(let value): value\n        }\n    }\n}\n")
}

// unionDoc takes the place of Update's own comment, which is about a struct.
const unionDoc = `Something that changed. Each holds the whole of it: a screen replaces what it
had. Updates of different kinds come in no fixed order.`

func swiftUnion(b *strings.Builder, t *apiType, names map[string]string) {
	swiftDoc(b, "", unionDoc, nil)
	fmt.Fprintf(b, "public enum %s: Decodable, Hashable, Sendable {\n", t.name)
	for _, f := range t.fields {
		swiftDoc(b, "    ", f.doc, names)
		fmt.Fprintf(b, "    case %s(%s)\n", swiftName(f.json), swiftType(*f.typ.elem))
	}
	b.WriteString("    /// A kind that this app does not know.\n    case unknown(String)\n\n")
	swiftKeys(b, t.fields, updateKind)
	b.WriteString("\n    public init(from decoder: any Decoder) throws {\n" +
		"        let values = try decoder.container(keyedBy: CodingKeys.self)\n")
	fmt.Fprintf(b, "        switch try values.decode(String.self, forKey: .%s) {\n", updateKind)
	for _, f := range t.fields {
		name := swiftName(f.json)
		fmt.Fprintf(b, "        case %q: self = .%s(try values.decode(%s.self, forKey: .%s))\n",
			f.json, name, swiftType(*f.typ.elem), name)
	}
	b.WriteString("        case let other: self = .unknown(other)\n        }\n    }\n}\n")
}

func swiftStep(b *strings.Builder, s apiStep, names map[string]string) {
	swiftDoc(b, "    ", s.doc, names)
	result := ""
	if s.result != nil {
		result = " -> " + swiftType(*s.result)
	}
	var params, fields, args []string
	for _, v := range s.values {
		name := swiftQuoted(v.json)
		param := name + ": " + swiftType(v.typ)
		if slices.Contains(optional, v.json) {
			param += " = " + swiftEmpty(v.typ)
		}
		params = append(params, param)
		fields = append(fields, fmt.Sprintf("            let %s: %s\n", name, swiftType(v.typ)))
		args = append(args, name+": "+name)
	}
	static, effects := "", " async throws(SessionError)"
	if s.atOnce() {
		effects = ""
	}
	if s.free {
		static = "static "
	}
	fmt.Fprintf(b, "    public %sfunc %s(%s)%s%s {\n", static, s.name(), strings.Join(params, ", "), effects, result)
	values := "NoValues()"
	if len(fields) > 0 {
		b.WriteString("        struct Values: Encodable, Sendable {\n" + strings.Join(fields, "") + "        }\n")
		values = "Values(" + strings.Join(args, ", ") + ")"
	}
	switch {
	case !s.atOnce() && s.result == nil:
		fmt.Fprintf(b, "        try await run(%q, %s)\n", s.name(), values)
	case !s.atOnce():
		fmt.Fprintf(b, "        return try await call(%q, %s)\n", s.name(), values)
	case s.result == nil:
		fmt.Fprintf(b, "        runNow(%q, %s)\n", s.name(), values)
	default:
		// It fails only once the session is closed.
		fmt.Fprintf(b, "        return callNow(%q, %s) ?? %s\n", s.name(), values, swiftEmpty(*s.result))
	}
	b.WriteString("    }\n")
}
