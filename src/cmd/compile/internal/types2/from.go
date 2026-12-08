// This file implements typechecking of from expressions

package types2

import (
	"cmd/compile/internal/syntax"
	. "internal/types/errors"
)

// fromExpr type-checks a query expression of form
//
//	from X in Y [where E] [orderby K [ascending|descending]] select A [limit N] [count]
//
// and sets x to a value of type []T, where T is the type of A (or int with count).
// adapted from src/cmd/compile/internal/types2/range.go
func (check *Checker) fromExpr(x *operand, e *syntax.FromExpr) (isFuncInst bool) {
	// check the data structure Y first (what it is and what type its elements are)
	var y operand
	check.expr(nil, &y, e.Y) // check type of data structure
	if !y.isValid() {
		x.invalidate()
		return
	}
	var elem Type
	switch t := y.typ().Underlying().(type) {
	case *Slice:
		elem = t.elem
	case *Array:
		elem = t.elem
	default:
		check.errorf(&y, InvalidRangeExpr, "cannot query over %s", &y)
		x.invalidate()
		return
	}

	// check that N is an integer before creating X
	// N is evaluated once for the whole query (like Y) so it shouldn't see X (because it shouldn't be able to use the query's variable)
	if e.N != nil {
		var n operand                             // blank form for N
		check.expr(nil, &n, e.N)                  // fill it in with what N is and its type
		check.assignment(&n, nil, "limit clause") // turns an untyped constant like limit 2 into an int
		if n.isValid() && !allInteger(n.typ()) {  // skip if N already had its own error
			check.errorf(&n, InvalidIndex, "limit %s must be an integer", &n)
		}
	}

	// create X so that E and A can find it
	check.openScope(e, "from")                                     // start a new, empty dictionary for this query
	defer check.closeScope()                                       // throw it away when fromExpr returns
	obj := newVar(LocalVar, e.X.Pos(), check.pkg, e.X.Value, elem) // make a variable (in our first example: name "num", type int)
	check.declare(check.scope, e.X, obj, syntax.EndPos(e.Y))       // X is visible from the end of "in Y" (Y is never nil) -- this states the position from which X is available

	// check that E is a boolean
	// taken from if and for statements (stmt.go:599)
	if e.E != nil {
		var cond operand
		check.expr(nil, &cond, e.E)
		if cond.isValid() && !allBoolean(cond.typ()) {
			check.error(e.E, InvalidCond, "non-boolean condition in where clause")
		}

		// syntax.Inspect calls passed function once for every node under E
		syntax.Inspect(e.E, func(n syntax.Node) bool {
			// check if node inside n is actually *syntax.BasicLit
			// if yes: lit is that node with the real type and ok = true
			// if no: lit is nil and ok = false
			if lit, ok := n.(*syntax.BasicLit); ok && lit.Kind == syntax.IntLit && lit.Value == "10" {
				check.error(lit, InvalidCond, "where clause can't contain 10")
			}
			return true // keep looking inside the other nodes
		})
	}

	// check that OrderBy is a valid key
	if e.OrderBy != nil {
		var key operand                               // create a "blank form" for the type checker with meta info about the expression (what kind it is, type, value, which builtin, etc)
		check.expr(nil, &key, e.OrderBy)              // the blank form is then filled in by the actual call to check.expr (args: the type we expect if any (here it's no expected type, so nil), the form to fill in, the expression to check)
		check.assignment(&key, nil, "orderby clause") // turns an untyped constant like orderby 1 into an int (like select)
		// isValid() just checks for problem in the expression itself (an undefined name, a bad operator, etc)
		if key.isValid() && !allOrdered(key.typ()) {
			check.errorf(&key, UndefinedOp, "cannot order by %s (type %s does not support <)", &key, key.typ())
		}
	}

	// check A and make the whole query a slice of A's type
	// (in our first example: A is "num", an int, so the query is []int)
	var a operand
	check.expr(nil, &a, e.A)
	check.assignment(&a, nil, "select clause")
	if !a.isValid() {
		x.invalidate()
		return
	}

	x.mode_ = value
	if e.Count {
		x.typ_ = Typ[Int] // count: the query is the number of results
	} else {
		x.typ_ = NewSlice(a.typ()) // the query is a slice of A's type
	}
	return
}

// fromExpr starts          scopes: [main's scope]
// step 1: check numbers    finds "numbers" in main's scope -> []int, so elem = int
// step 2: openScope        scopes: [main's scope] -> [from scope: empty]
//         declare          scopes: [main's scope] -> [from scope: num=int]
// step 3: check E          "num" found in from scope -> int, so num % 2 is fine
// step 4: check A          "num" found again -> int
// fromExpr returns         closeScope runs; scopes: [main's scope]
