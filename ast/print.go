package ast

// Print returns a formatted, human-readable representation
// of the AST rooted at the given node.

import (
	"fmt"
	"strings"
)

func Print(node Node) string {
	var builder strings.Builder

	printNode(&builder, node, 0)

	return builder.String()
}

// printNode writes a textual representation of node into builder
// indenting child nodes according to depth.
func printNode(builder *strings.Builder, node Node, depth int) {
	indent := strings.Repeat("  ", depth)

	switch n := node.(type) {
	case *Native:
		fmt.Fprintf(builder, "%sNative(%s,flags=%s,captures=%d)\n", indent, n.Profile, n.Flags, n.Captures)
	case *Backreference:
		fmt.Fprintf(builder, "%sBackreference(%d,%s)\n", indent, n.Index, n.Name)
	case *Empty:
		fmt.Fprintf(builder, "%sEmpty\n", indent)
	case *Atomic:
		fmt.Fprintf(builder, "%sAtomic\n", indent)
		printNode(builder, n.Expr, depth+1)
	case *Possessive:
		fmt.Fprintf(builder, "%sPossessive\n", indent)
		printNode(builder, n.Expr, depth+1)
	case *FlagDirective:
		fmt.Fprintf(builder, "%sFlags(%s)\n", indent, n.Spec)
	case *Boundary:
		fmt.Fprintf(builder, "%sBoundary(negative=%t)\n", indent, n.Negative)
	case *Lookbehind:
		fmt.Fprintf(builder, "%sLookbehind(negative=%t)\n", indent, n.Negative)
		printNode(builder, n.Expr, depth+1)
	case *Lookahead:
		fmt.Fprintf(builder, "%sLookahead(negative=%t)\n", indent, n.Negative)
		printNode(builder, n.Expr, depth+1)
	case *Group:
		if n.Flags != "" {
			fmt.Fprintf(builder, "%sFlags(%s)\n", indent, n.Flags)
		}
		if n.Name != "" {
			fmt.Fprintf(builder, "%sGroup(%d,%s)\n", indent, n.Index, n.Name)
		} else {
			fmt.Fprintf(builder, "%sGroup(%d)\n", indent, n.Index)
		}
		printNode(builder, n.Expr, depth+1)
	case *Repeat:
		if n.Lazy {
			fmt.Fprintf(builder, "%sLazy\n", indent)
		}
		fmt.Fprintf(builder, "%sRepeat(%d,%d)\n", indent, n.Min, n.Max)
		printNode(builder, n.Expr, depth+1)
	case *Literal:
		fmt.Fprintf(builder, "%sLiteral(%c)\n", indent, n.Value)

	case *Dot:
		fmt.Fprintf(builder, "%sDot\n", indent)

	case *Concat:
		fmt.Fprintf(builder, "%sConcat\n", indent)
		printNode(builder, n.Left, depth+1)
		printNode(builder, n.Right, depth+1)
	case *Alternation:
		fmt.Fprintf(builder, "%sAlternation\n", indent)
		printNode(builder, n.Left, depth+1)
		printNode(builder, n.Right, depth+1)
	case *Star:
		if n.Lazy {
			fmt.Fprintf(builder, "%sLazy\n", indent)
		}
		fmt.Fprintf(builder, "%sStar\n", indent)
		printNode(builder, n.Expr, depth+1)
	case *Plus:
		if n.Lazy {
			fmt.Fprintf(builder, "%sLazy\n", indent)
		}
		fmt.Fprintf(builder, "%sPlus\n", indent)
		printNode(builder, n.Expr, depth+1)
	case *Question:
		if n.Lazy {
			fmt.Fprintf(builder, "%sLazy\n", indent)
		}
		fmt.Fprintf(builder, "%sQuestion\n", indent)
		printNode(builder, n.Expr, depth+1)
	case *CharClass:
		prefix := ""
		if n.Negated {
			prefix = "^"
		}
		fmt.Fprintf(builder, "%sCharClass(%s%s)\n", indent, prefix, formatRanges(n.Ranges))
	case *StartAnchor:
		if n.Multiline {
			fmt.Fprintf(builder, "%sStartAnchor(multiline)\n", indent)
		} else {
			fmt.Fprintf(builder, "%sStartAnchor\n", indent)
		}
	case *EndAnchor:
		if n.Multiline {
			fmt.Fprintf(builder, "%sEndAnchor(multiline)\n", indent)
		} else {
			fmt.Fprintf(builder, "%sEndAnchor\n", indent)
		}
	default:
		fmt.Fprintf(builder, "%sUnknown\n", indent)
	}
}

// formatRanges renders a character class's ranges as a comma-separated
// string, e.g. "a-z,0-9,_".
func formatRanges(ranges []CharRange) string {
	parts := make([]string, len(ranges))

	for i, r := range ranges {
		if r.Lo == r.Hi {
			parts[i] = string(r.Lo)
		} else {
			parts[i] = fmt.Sprintf("%c-%c", r.Lo, r.Hi)
		}
	}

	return strings.Join(parts, ",")
}
