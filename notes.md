# Notes: adding a `from` query expression to Go

Goal: support LINQ-style queries as an expression:

```go
var numQuery = from num in numbers where (num % 2) == 0 select num   // []int
```

Grammar (`[ ]` = optional):

```
from X in Y [where E] [orderby K [ascending|descending]] select A [limit N] [count]
```

### Supported clauses

| clause | required? | field | what it does | rules (checked in `types2/from.go`) |
|---|---|---|---|---|
| `from X` | required | `X` | names the variable for the current element | X is visible in where / orderby / select, not in Y or N |
| `in Y` | required | `Y` | the data to query | must be a slice or array |
| `where E` | optional | `E` (nil if absent) | keeps elements where E is true | must be boolean |
| `orderby K` | optional | `OrderBy` (nil if absent) | sorts by K (stable insertion sort) | K must support `<` |
| `ascending` / `descending` | optional, only after `orderby K` | `Desc` | sort direction (default: ascending) | none |
| `select A` | required | `A` | what each result is; the query is `[]T` with T = type of A (`int` with `count`) | untyped constants default (e.g. `select 1` -> `int`) |
| `limit N` | optional | `N` (nil if absent) | keeps the first N results (after sorting) | must be an integer; evaluated once |
| `count` | optional, last | `Count` | the query's value is the number of results (`int`) instead of the results (`[]T`) | none; the query is then an `int` everywhere it's used |

- **Clause order is fixed**, as in the grammar line above.
- **Keywords:** `select` is Go's real keyword. `from`, `in`, `where`, `orderby`, `ascending`,
  `descending`, `limit` and `count` are contextual keywords (they're plain names to the scanner, recognized only by
  position, so they still work as variable names)
- **The query must stay on one line** (Go inserts a semicolon after a name at the end of a line).
- **An unused X is an error** (`declared and not used`), like an unused `range` variable.
- **Queries can be nested:** as Y, or inside where / select.
- **Not supported yet:** `let`, `join`, `group by`, `into`, multiple orderby keys, several
  `from` clauses, and queries at package level.

**Status: works end to end.** Tests: `go test cmd/internal/testdir -run='Test/linq/'` (from
`src/`). Small example programs: `src/my-tests/`.

---

## Overview: the whole pipeline

The compiler handles source in stages. Each stage has a switch over "kinds of thing", and
a new kind of expression needs a case in every switch it passes through. Every error we hit
along the way was one of those switches reaching `default:` for `FromExpr`.

```
main.go (source text)
   │
   │  1. scanner          syntax/scanner.go       NO CHANGE: from/in/where stay ordinary names
   ▼
tokens  (_Name "from", _Name "num", _Name "in", ..., _Select, ...)
   │
   │  2. parser           syntax/parser.go        operand: _Name "from" + _Name -> fromExpr()
   ▼
syntax tree (AST)         syntax/nodes.go         FromExpr{X, Y, E, A}
   │
   │  3. type checker     types2/expr.go,         declare X in a new scope, check Y / E / A,
   │                      types2/from.go          result type = []T
   ▼
typed syntax tree + types2.Info (types, Defs, Uses)
   │
   │  4. syntax walker    syntax/walk.go          visit FromExpr's children
   │  5. noder writer     noder/writer.go         write exprFrom + pos, type, Y, X, E, A, rtype
   ▼
binary encoding           noder/codes.go          exprFrom = the code for "a query follows"
   │
   │  6. noder reader     noder/reader.go         read parts back, BUILD range / if / append IR
   ▼
IR (ir.Node)              ORANGE, OIF, OAS, OAPPEND (all existing node kinds)
   │
   │  7. rest of the compiler: IR typecheck, inlining, escape analysis, walk, SSA, codegen
   │     NO CHANGE: they only see an ordinary loop
   ▼
machine code  ->  0 2 4 6
```

| Stage | Error before the fix | Fix |
|---|---|---|
| scanner | (keywords broke std library, see section 1) | revert, use contextual keywords |
| parser | `unexpected name num` / `expected select` | `operand` + `fromExpr` + `wantInQuery` (section 3) |
| types2 | `unknown expression type *syntax.FromExpr` (`types2/expr.go:1296`) | `exprInternal` case + `check.fromExpr` (section 4) |
| walker | `unknown node type *syntax.FromExpr` (`syntax/walk.go:312`) | `case *FromExpr` (section 5) |
| writer | `unexpected expression: &{...} (*syntax.FromExpr)` (`noder/writer.go:1972`) | `exprFrom` code + writer case (section 6) |
| reader | (would be `unhandled expression`, `reader.go:2208`) | reader case that builds the loop (section 6) |

The split to remember: everything up to the writer works on the **syntax tree**. The reader
builds a **second, separate tree** (the IR). The query's meaning is decided in the reader.

---

## Files changed (vs. upstream commit 29cfee917f)

All paths are under `src/cmd/compile/internal/`.

| File | Change |
|---|---|
| `syntax/nodes.go` | new `FromExpr` node |
| `syntax/parser.go` | detect and parse queries (`operand`, `fromExpr`, `wantInQuery`) |
| `types2/expr.go` | `case *syntax.FromExpr` in `exprInternal` |
| `types2/from.go` | new file: `check.fromExpr` |
| `syntax/walk.go` | `case *FromExpr` so the tree walker visits its children |
| `noder/codes.go` | new expression code `exprFrom` (end of the `codeExpr` list) |
| `noder/writer.go` | `case *syntax.FromExpr` in `writer.expr` (~line 2056) |
| `noder/reader.go` | `case exprFrom` in `reader.expr` (~line 2401): builds the loop |
| `syntax/tokens.go`, `token_string.go`, `scanner.go` | changed, then reverted, so no net change (see "Keywords") |

Also: `src/my-tests/main.go` and `two.go` (test programs), `running-instructions.md` (how to
build and run).

---

## 1. Keywords: tried, then reverted

**First attempt (commits d8e1b6db2c, 89c8063404):** added `_From`, `_In`, `_Where` as real
tokens in `tokens.go`, regenerated `token_string.go`, and grew `keywordMap` in `scanner.go`
from `1 << 6` to `1 << 7`.

**Why it broke:** anything that is a keyword can never be used as a variable name. The std
library uses `in`, `from` and `where` as names all the time (roughly 1900 / 1000 / 300 files),
so make.bash failed compiling the runtime:

```
runtime/metrics.go:39:15: syntax error: unexpected in, expected )
    compute func(in *statAggregate, out *metricValue)
```

**Fix (commit 985606096e): contextual keywords.** Take from, in and where back out of the
keyword list so they stay ordinary names. Then in the parser, treat a from identifier
specially only where it starts a query, and check for the names in / where with
`p.tok == _Name && p.lit == "in"` instead of `p.want(_In)`. select is already a keyword, so
it's fine.

The idea is that from, in and where stay ordinary names everywhere, and the parser only
treats them specially where a query could start. C# does exactly this for LINQ: from, where
and select are contextual keywords there, so old C# code with a variable named from still
compiles.

`tokens.go`, `token_string.go` and `scanner.go` are now identical to upstream.
`token_string.go` was restored with `git checkout 29cfee917f -- token_string.go`, because
stringer couldn't run while the toolchain was broken.

---

## 2. AST node: `syntax/nodes.go`

```go
FromExpr struct {
	X *Name // from X
	Y Expr  // in Y
	E Expr  // where E
	A Expr  // select A
	expr
}
```

- **Expression, not a statement** (commit c5506e5ee7), because a query produces a value that
  you assign (`var numQuery = from ...`).
- **`X` is a `*Name`, not an `Expr`.** X *declares* a new variable, like `i` in
  `for i := range s` or `x` in `func(x int)`. It's never evaluated. If it allowed Expr then
  these would also be valid:
  ```
  from a + b in numbers where ... select ...
  from f() in numbers where ... select ...
  from nums[0] in numbers where ... select ...
  ```
  With `p.name()` the parser rejects them right away, and the type checker always gets a
  plain identifier it can declare. (`RangeClause` uses `Lhs Expr` only because Go allows
  `for k, v = range m`, which assigns to existing things like `a[i]`. Queries have no
  assignment form.)
- **Position:** every node embeds `node{pos Pos}`. `s.pos` is used for error locations
  (`types2` reads it via `syntax.StartPos`) and later for line tables / stack traces.

---

## 3. Parser: `syntax/parser.go`

### Detecting a query: in `operand`, `case _Name:`

```go
case _Name:
	if p.lit == "from" {
		pos := p.pos()
		name := p.name()      // consume "from"
		if p.tok == _Name {   // from followed by a name is a query
			return p.fromExpr(pos)
		}
		return name           // otherwise it's just a normal variable
	}
	return p.name()
```

- **Why "from followed by a name" works:** in valid Go, an identifier inside an expression is
  never directly followed by another identifier. `from - 1`, `f(from)` and `from.x` are all
  still fine. Parameter lists like `func(in *T)` go through `paramDeclOrNil`, not `operand`,
  so they aren't affected.
- **Why consume `from` first:** the parser only sees one token at a time (`p.tok`), so it has
  to move past `from` to see what follows. That's why `fromExpr` takes `pos` instead of
  calling `p.want(_From)` itself.
- **Why pass `pos`:** by the time `fromExpr` runs, `p.pos()` points at `num`, not `from`.
  Using the saved `pos` makes errors point at the start of the query (`main.go:8:17`).
- This had to go into the *existing* `case _Name:`. A second `case _Name:` in the same
  switch is a "duplicate case" compile error.
- The old `case _From:` in `unaryExpr` was removed (no `_From` token anymore).

### Parsing the rest: `fromExpr`

```go
s.X = p.name()         // declared variable
p.wantInQuery("in")
s.Y = p.expr()
p.wantInQuery("where")
s.E = p.expr()
p.want(_Select)        // select is still a real keyword
s.A = p.expr()
```

`p.expr()` stops at a name it doesn't expect (`numbers where ...` -> parses `numbers`, stops
at `where`), which is what lets `wantInQuery` pick up the next word.

### Consuming tokens

Neither function consumes directly. `p.next()` is what moves the parser forward, and both call it.

- want(tok) checks that the current token is tok, moves past it and throws it away. It's for
  tokens whose only job is to be there, like ), { or _Select.
- name() checks that the current token is a _Name, saves its spelling in a *Name node, moves
  past it and returns the node. You need the node in the case where from turns out to be an
  ordinary variable.

### `wantInQuery(word)`: `want()` for contextual keywords

```go
if p.tok == _Name && p.lit == word {
	p.next()
	return
}
p.syntaxError("expected " + word)
p.advance()
```

- **`p.tok == _Name`:** all identifiers share the token type `_Name`. Only `p.lit` (the
  spelling) tells them apart. This check also guarantees `p.lit` is current: the scanner only
  sets `lit` for names, literals, semicolons and keywords (`scanner.go:39`), so on an
  operator like `+` it still holds the previous token's text.
- **`p.lit == word`:** without it, any name would be accepted (`from num banana numbers ...`).
- **`syntaxError("expected " + word)`:** reports the error. The `"expected "` prefix makes it
  print `syntax error: unexpected name inn, expected in`. Parsing continues afterwards (up to
  10 errors).
- **`advance()`:** with no arguments it skips exactly one token, so a typo like `inn` causes
  one error instead of a chain of follow-up errors.

### Limitation

Keep a query on one line. Go inserts a semicolon after a name at the end of a line, so a
newline before `where` ends the expression. (Real keywords would have the same problem.)

---

## 4. Type checking: `types2/expr.go` and `types2/from.go`

### `exprInternal` (`types2/expr.go`)

`exprInternal` is the type checker's main expression function: a big type switch on the
node type. Without a case, `FromExpr` hit `default:` and panicked with
`unknown expression type *syntax.FromExpr`. Added (same pattern as `CompositeLit`):

```go
case *syntax.FromExpr:
	check.fromExpr(x, e)
	if !x.isValid() {
		goto Error
	}
```

### `check.fromExpr` (`types2/from.go`), adapted from `rangeStmt` in `types2/range.go`

An **operand** is the type checker's record of a checked expression: the expression, its mode
(value, constant, type, invalid...) and its type. `x` is the operand for the whole query, so
setting `x.mode_` / `x.typ_` is how `fromExpr` "returns" its result.

Steps 1, 3 and 4 all have the same shape: **check an expression, then ask something about its
type.** Step 2 is different: it **creates** something.

1. **Check Y.** `check.expr` on `numbers` gives `[]int`. Is its underlying type a `*Slice` or
   `*Array`? If so, keep the element type (`elem = int`) for step 2. Otherwise, error
   `cannot query over ...`. This uses a 2-case switch instead of `rangeKeyVal`, which handles
   maps, strings, channels, ints and iterators too.
2. **Create X so E and A can find it.** When checking `num % 2`, `check.ident` looks `num`
   up with `lookupScope` (walks the current scope, then its parents). Without this step you
   get `undefined: num`.
   - `openScope(e, "from")`: start a new, empty dictionary for this query.
   - `defer closeScope()`: throw it away when `fromExpr` returns, so `num` doesn't leak
     outside the query (like a `for` loop variable).
   - `newVar(LocalVar, pos, pkg, "num", elem)`: make the variable, already knowing its type.
   - `declare(check.scope, e.X, obj, ...)`: put `num` -> that variable in the dictionary. It
     also calls `recordDef` (records that this identifier defines this object) and reports
     "redeclared" errors.
   - Y is checked *before* `openScope`, so `num` isn't visible inside Y (same as range).
3. **Check that E is a boolean.** Taken from the `if`/`for` conditions (`stmt.go:599`):
   `allBoolean(cond.typ())`, else `non-boolean condition in where clause`.
4. **Check A and make the whole query a slice of A's type.**
   `check.assignment(&a, nil, "select clause")` gives untyped constants their default type
   (`select 1` -> `int`; otherwise it would be a slice of "untyped int"). Then
   `x.mode_ = value`, `x.typ_ = NewSlice(a.typ())`.

```
fromExpr starts          scopes: [main's scope]
step 1: check numbers    finds "numbers" in main's scope -> []int, so elem = int
step 2: openScope        scopes: [main's scope] -> [from scope: empty]
        declare          scopes: [main's scope] -> [from scope: num=int]
step 3: check E          "num" found in from scope -> int, so num % 2 is fine
step 4: check A          "num" found again -> int
fromExpr returns         closeScope runs; scopes: [main's scope]
```

Notes:
- The `return` at the end of `fromExpr` is needed only because of the leftover
  `(isFuncInst bool)` result from the copied code. Removing that result removes the need.
- An unused X (`from num in xs where true select 0`) gives Go's normal
  "declared and not used" error. `check.usedVars[obj] = true` would silence it.

---

## 5. Tree walker: `syntax/walk.go` (commit 3016768364)

After type checking, the error was:
```
internal compiler error: panic: internal error: unknown node type *syntax.FromExpr
```
from the `default` case at `syntax/walk.go:312`. This meant **type checking passed**: the
walk is called at `noder/irgen.go:110`, right after `conf.Check(...)` (the type checker).

`walk.go` is the syntax tree's generic visitor (`syntax.Inspect` / `syntax.Walk`). For each
node type it knows which children to visit. Added, after `*ListExpr`, in source order:

```go
case *FromExpr:
	w.node(n.X)
	w.node(n.Y)
	w.node(n.E)
	w.node(n.A)
```

### Why `walk.go` and not `ir/node.go`: two separate trees

| | Syntax tree (`syntax`) | IR (`ir`) |
|---|---|---|
| Where | `syntax/nodes.go` | `ir/node.go` |
| Built by | the parser | the noder |
| Used by | `types2`, the noder | everything after: inlining, escape analysis, SSA, codegen |
| Shape | close to the source, one Go type per kind of syntax (`FromExpr`, `Operation`, ...) | one `Node` interface with an `Op` code (`OFOR`, `ORANGE`, `OAPPEND`, ...) |

```
source -> parser -> syntax tree -> types2 -> noder -> IR -> ... -> machine code
                    (FromExpr)                       (ir.Node)
```

`FromExpr` only exists in the syntax tree. The panic was in the syntax tree's walker, before
anything reached IR, so the fix belongs in `syntax/walk.go`.

**Naming trap:** `cmd/compile/internal/walk` is a *different* thing: a late compiler pass
over IR. `syntax/walk.go` is just a tree visitor for the syntax tree.

---

## 6. Noder: `codes.go`, `writer.go`, `reader.go` (commit b8f67dd763)

### Where the error came from

`noder/writer.go:1972`, the `default` case of `writer.expr`'s type switch:

```
my-tests/main.go:8:17: internal compiler error: unexpected expression: &{0x... 0x... ...} (*syntax.FromExpr)
```

Same pattern as the earlier errors: a switch over node types with no case for ours. The
`&{0x4641...}` is just the `FromExpr` struct's pointer fields printed.

### How the noder works

```
syntax tree + types ──writer.go──> compact binary encoding ──reader.go──> IR
```

- **The writer records, the reader builds.** The writer doesn't decide anything. It just
  writes down the parts of the query in a fixed order. The reader reads them back and
  assembles the IR.
- **`writer.go`** goes through the checked syntax tree and writes each expression as a code
  from `codes.go` followed by its parts.
- **`reader.go`** reads the code, switches on it (`reader.go:2208`, `panic("unhandled
  expression")` for unknown codes), and builds IR nodes.
- The same encoding is used to save packages for importing and inlining, which is why there's
  a writer and a reader even inside one compile.
- **The order is a contract.** The reader must read things back in exactly the order the
  writer wrote them, or it interprets the wrong bytes ("locals table has desynced",
  "unhandled expression", ...).

### `codes.go`: why we needed a new code

The writer and reader only talk through a stream of numbers. The first thing written for
every expression is a code saying what kind it is, and the reader switches on that code to
know how to read the rest. Without its own code, the reader has no way to recognize a query.
Reusing an existing code (e.g. `exprCall`) would make the reader interpret our parts as a
function call's parts.

```go
	exprReshape
	exprRuntimeBuiltin // ...
	exprFrom           // from X in Y where E select A
)
```

- Codes are made with `iota`, so each one is just its position in the list. Adding at the
  **end** gives `exprFrom` a new number and leaves all existing numbers alone.
- `codes.go` has **several lists**, one per kind of thing: `codeStmt` (`stmtIf`, `stmtFor`,
  ...), `codeExpr` (ours), `codeAssign`, `codeDecl`. They can reuse numbers (`stmtEnd`,
  `exprConst`, `assignBlank` are all 0) because the reader always knows which kind it
  expects: `r.stmt()` reads statement codes, `r.expr()` reads expression codes.
- Lists are short because many forms share a code and write the details afterwards: both
  kinds of `for` share `stmtFor` plus a bool (`writer.go:1603`), all binary operators share
  `exprBinaryOp` plus `w.op(...)`, every constant is `exprConst`, and parentheses have no code
  (removed by `syntax.Unparen`).
- Our query needs no `stmtFor` / `stmtIf` in the encoding: the writer only writes `exprFrom`
  and its parts, and the reader calls `ir.NewRangeStmt` / `ir.NewIfStmt` directly.

### Writer: `case *syntax.FromExpr` in `writer.expr`

```go
case *syntax.FromExpr:
	w.Code(exprFrom)          // a from expression comes next
	w.pos(expr)               // where it is (main.go:8:17)
	typ := w.p.typeOf(expr)   // the type types2 gave the whole query ([]T)
	w.typ(typ)
	w.expr(expr.Y)            // the data structure
	w.assign(expr.X)          // declare X as a new local
	w.expr(expr.E)            // the where expression
	w.expr(expr.A)            // the select expression
	w.rtype(sliceElem(typ))   // element type descriptor for append (reader sets it as app.RType)
```

- **`w.p.typeOf(expr)`** asks types2 for the type it recorded: the `x.typ_ = NewSlice(...)`
  from `fromExpr` comes back here.
- **`w.expr(...)`** writes a whole subexpression recursively (like `check.expr` in types2).
- **`w.assign(expr.X)`** is the same helper range loops use for their variables
  (`writer.go:1605`). It finds `X` in `info.Defs` (filled in by our `check.declare`), writes
  `assignDef` + name + type, and calls `addLocal`, which gives X a **slot number** in the
  function's table of locals.
- **`w.rtype(...)`** is runtime type info `append` needs. Normal `append` calls write it
  too (`writer.go:2171`).
- The top of `writer.expr` already writes an `exprReshape` code + type before reaching our
  case. The reader handles that by itself before reaching ours.

**Why X must be written before E and A (required):** when `w.expr(expr.E)` reaches `num`,
it doesn't write the name. It writes "local #3", looked up in the slot table (`useLocal`,
`writer.go:1314`). If `E` were written before `w.assign(X)`, `num` wouldn't be in the table
yet, and the writer would treat it as a variable captured from outside the function (the
`closureVars` branch). Same idea as step 2 of type checking.

**Why Y is written before X (a choice, not required):** types2 already guarantees Y can't
refer to the new X. `writer.forStmt` actually writes the loop variables *first*
(`writer.go:1605-1606`). We keep Y first because it matches the source order and the runtime
order (Y is evaluated once, before the loop).

### Reader: `case exprFrom` in `reader.expr`

The reader and writer build a second, separate tree, the IR, from scratch using the AST, one
node at a time, by calling constructors.

**First half: read the parts back, in the writer's order.** Each line pairs with one writer
line:

```go
pos := r.pos()            // w.pos(expr)
typ := r.typ()            // w.typ(typ)            -> []T
y := r.expr()             // w.expr(expr.Y)
x, _ := r.assign()        // w.assign(expr.X)      -> X, a new local in slot #N
name := x.(*ir.Name)
cond := r.expr()          // w.expr(expr.E)        ("local #N" -> the same X)
sel := r.expr()           // w.expr(expr.A)
rtype := r.rtype(pos)     // w.rtype(...)
```

`r.assign()` is the reader side of `w.assign`: it creates X as a real local
(`r.curfn.NewLocal`, `reader.go:1910`) and puts it in the slot table, so when `r.expr()` reads
"local #N" inside E and A it finds the same variable.

**Second half: build the loop.** The query becomes:

```go
tmp := []T(nil)
for _, X := range Y {
	if E {
		tmp = append(tmp, A)
	}
}
// value of the expression: tmp
```

Nodes are built **from the inside out**, because each node needs its children to exist first
(the `if` needs the append statement, the loop needs the `if`):

```go
// the result slice: a hidden local of the query's type, set to its zero value (nil slice)
tmp := r.temp(pos, typ)                                            // typecheck.TempAt, reader.go:3166
zero := ir.NewAssignStmt(pos, tmp, nil)                            // nil RHS = "zero it" (walk/range.go:90)

// innermost statement: tmp = append(tmp, A)
app := ir.NewCallExpr(pos, ir.OAPPEND, nil, []ir.Node{tmp, sel}) // nil = no function value, it's a builtin
app.RType = rtype                                                  // element type, used if append has to grow the slice
appendStmt := ir.NewAssignStmt(pos, tmp, app)                      // assign the result back to tmp

// only append when the where condition holds: if E { appendStmt }
ifStmt := ir.NewIfStmt(pos, cond, []ir.Node{appendStmt}, nil)     // condition, then-body, else-body (none)

// loop over Y with X as the loop variable: for _, X := range Y { ifStmt }
blank := typecheck.AssignExpr(r.curfn, ir.BlankNode)                    // "_" for the index (reader.go:1905)
rang := ir.NewRangeStmt(pos, blank, name, y, []ir.Node{ifStmt}, true) // key, value, range over, body, new X per iteration (Go 1.22)
rang.Def = r.initDefn(rang, []*ir.Name{name})                         // X is declared by this loop (:=), like reader.forStmt

// IR-level typecheck (NOT types2): fills in internal types/flags on the new nodes.
// Typechecking rang also covers everything inside it.
init := []ir.Node{
	typecheck.Stmt(r.curfn, zero),
	typecheck.Stmt(r.curfn, rang),
}

// an expression can't contain statements directly, so attach them as an "init" list:
// run init first, then the expression's value is tmp
return ir.InitExpr(init, tmp)                                      // ir/node.go:522
```

- **`typecheck` is not types2.** It's a much lighter pass over IR nodes that sets their types
  and internal flags. Real type errors were already caught in types2. Every node the reader
  builds must go through it, or `reader.expr` fails with "missed typecheck" (`reader.go:2209`).
- **`OAPPEND`** is the IR's built-in append, the same op `typecheck.Call` produces for a normal
  `append(...)` call (`reader.go:2493`).

### Where the loop comes from

**We don't change the syntax tree at all.** After the noder, the syntax tree still contains
our `FromExpr`, untouched. The reader builds the IR from scratch for *everything*: for a
`for` loop the user typed, `reader.forStmt` calls `ir.NewRangeStmt` (`reader.go:1933`). For a
query there's no loop in the source, but nothing stops the reader from calling
`ir.NewRangeStmt` anyway: it creates a loop the user never wrote. The IR has no node for
"query", so the query is expressed with nodes it does have (like translating a word that
doesn't exist in another language into a phrase: "loop, test, append").

```
Syntax tree (unchanged)            IR tree (built by the reader)

FromExpr                           OCONVNOP              <- from ir.InitExpr
├─ X: num                          ├─ init:
├─ Y: numbers                      │  ├─ OAS  tmp = nil   (zero)
├─ E: (num % 2) == 0               │  └─ ORANGE  _, num := range numbers   (rang)
└─ A: num                          │     └─ body:
                                   │        └─ OIF  (num % 2) == 0         (ifStmt)
                                   │           └─ body:
                                   │              └─ OAS  tmp = OAPPEND(tmp, num)   (appendStmt / app)
                                   └─ value: tmp
```

The leaves (`numbers`, `(num % 2) == 0`, `num`) aren't new: they're `y`, `cond`, `sel`, which
`r.expr()` already turned into IR in the first half. The second half adds the boxes around
them. Because the result only uses ordinary loops, `if`s and `append`s, nothing after the
reader needs to know queries exist, so **no new `Op` in `ir/node.go`**.

### Caveats

- Debug-info scopes are left out. Range loops also call `openScope`/`closeScope` on both
  sides, but that only affects which variables a debugger shows where. If added, add them to
  the writer and reader together, in the same position.
- A query at package level (`var q = from ...` outside a function) won't work: the reader
  needs `r.curfn` for the temp and X.

### Alternative (not chosen): rewrite the syntax tree

Range-over-func loops are rewritten *in the syntax tree* after type checking by
`rangefunc.Rewrite` (`noder/irgen.go:214`). We could rewrite `FromExpr` into ordinary syntax
there instead. The catch is that every new syntax node needs its type info recorded by hand,
because `types2` has already run. The writer/reader approach is the usual way expressions get
added and keeps everything in the noder.

### Result

`go run my-tests/main.go` prints `0 2 4 6`. (The `%` zsh showed after it just meant the
output didn't end with a newline. Add `fmt.Println()` after the loop to get rid of it.)

---

## 7. Writing the IR code in the reader implementation for new clauses

Most changes (reordering clauses, new keywords, new errors, stricter checks) only touch the
parser and types2. The reader comes in when a feature changes **what code the query runs**.
It always follows the same recipe.

### Recipe

1. **Read the new field** in `case exprFrom` at the same spot the writer wrote it
   (e.g. `n := r.optExpr()` right after `sel := r.expr()`, matching `w.optExpr(expr.N)`).
   If you move one side, move the other.
2. **Write the Go you want generated** as a line in the big comment at the top of the case,
   marked `[clause]`, so each section of code maps to a line of the comment.
3. **Translate each piece** with the table below, building from the inside out (a node's
   children must exist before the node).
4. **Store an expression from the stream in a temp if it's used more than once.** IR is a
   tree: expression nodes can't appear in two places, but `*ir.Name`s (variables) can. A temp
   also makes sure the user's expression is evaluated exactly once.
5. **Add the new statements to `init`** in the order they should run, each wrapped in
   `typecheck.Stmt(r.curfn, ...)`. A statement that's built but not added to `init` never
   runs (and Go complains `declared and not used` if it's a variable). Statements can also
   ride along inside another statement's init list (`stmt.PtrInit().Append(...)`), like
   `if x := ...; cond {}`. Then only the outer statement goes in `init`.
6. **Rebuild** (`go install cmd/compile`), run the program, then `go test
   cmd/internal/testdir -run='Test/linq/'`.

### Go -> IR table

| Go you want | IR to build |
|---|---|
| hidden variable of type T | `r.temp(pos, T)` |
| types `int` / `bool` / `[]T` | `types.Types[types.TINT]` / `types.Types[types.TBOOL]` / `types.NewSlice(T)` |
| `5` | `ir.NewBasicLit(pos, types.Types[types.TINT], constant.MakeInt64(5))` |
| `a = b` | `ir.NewAssignStmt(pos, a, b)` (`b` = `nil` means the zero value) |
| `a += 1` | `ir.NewAssignOpStmt(pos, ir.OADD, a, one)` |
| `a, b = c, d` | `ir.NewAssignListStmt(pos, ir.OAS2, []ir.Node{a, b}, []ir.Node{c, d})` |
| `x < y` (also `OGT OLE OGE OEQ ONE OADD OSUB OMUL OMOD`) | `ir.NewBinaryExpr(pos, ir.OLT, x, y)` |
| `x && y` / `x \|\| y` | `ir.NewLogicalExpr(pos, ir.OANDAND, x, y)` / `ir.OOROR` |
| `!x` | `ir.NewUnaryExpr(pos, ir.ONOT, x)` |
| `len(s)` | `ir.NewUnaryExpr(pos, ir.OLEN, s)` |
| `s[i]` | `ir.NewIndexExpr(pos, s, i)` |
| `s[lo:hi]` (`nil` for a missing bound) | `ir.NewSliceExpr(pos, ir.OSLICE, s, lo, hi, nil)` |
| `append(s, v)` | `ir.NewCallExpr(pos, ir.OAPPEND, nil, []ir.Node{s, v})`, then set `.RType` (an `r.rtype(pos)` read from the stream) |
| `int(x)` | `typecheck.Conv(r.curfn, x, types.Types[types.TINT])` |
| `if c { body }` | `ir.NewIfStmt(pos, c, body, nil)` |
| `if init; c { body }` | build the `if`, then `ifStmt.PtrInit().Append(init)` |
| `for init; cond; post { body }` | `ir.NewForStmt(pos, init, cond, post, body, false)` |
| `for _, x := range y { body }` | see `rang` in `case exprFrom` (needs `rang.Def = r.initDefn(...)`) |
| a statement list as an expression's value | `ir.InitExpr(stmts, value)` |

### Worked example: `limit N`

Go we want, after the sort:

```go
if lim := int(N); lim < len(tmp) {
	tmp = tmp[:lim]
}
```

```go
// if lim := int(N); lim < len(tmp) { tmp = tmp[:lim] }     [limit]
var limitIf ir.Node
if n != nil {
	// lim := int(N)   (a temp, because N is used twice and IR nodes can't be shared)
	lim := r.temp(pos, types.Types[types.TINT])
	setLim := ir.NewAssignStmt(pos, lim, typecheck.Conv(r.curfn, n, types.Types[types.TINT]))

	// tmp = tmp[:lim]
	cut := ir.NewAssignStmt(pos, tmp, ir.NewSliceExpr(pos, ir.OSLICE, tmp, nil, lim, nil))

	// if <setLim>; lim < len(tmp) { <cut> }
	ifStmt := ir.NewIfStmt(pos,
		ir.NewBinaryExpr(pos, ir.OLT, lim, ir.NewUnaryExpr(pos, ir.OLEN, tmp)),
		[]ir.Node{cut}, nil)
	ifStmt.PtrInit().Append(setLim) // runs before the condition; typecheck checks it too
	limitIf = ifStmt
}
// ...
if n != nil {
	init = append(init, typecheck.Stmt(r.curfn, limitIf)) // if lim := int(N); lim < len(tmp) { ... }
}
```

### Common reader errors

| error | usual cause |
|---|---|
| `declared and not used: x` | built a node but never put it in `init` (or `:=` inside an `if` shadowed the outer variable; use `=`) |
| `locals table has desynced`, `unhandled expression`, odd panics | writer and reader read/write in different orders |
| `... missed typecheck` | a new statement wasn't wrapped in `typecheck.Stmt` |
| `mismatched types` / invalid operation in typecheck | operands of different types, e.g. `int64 < int`; convert with `typecheck.Conv` |
| strange results or crashes in later passes | the same expression node used in two places; put it in a temp first |

---

## Next steps / TODO

- [x] **`syntax/walk.go`:** add a case so the tree walker can visit `FromExpr`'s children
      (commit 3016768364).
- [x] **noder:** `codes.go` (`exprFrom`), `writer.go` case, `reader.go` case that builds the
      range / if / append loop (commit b8f67dd763).
- [ ] **Optional `where`** (optional in C#): same "check if present" pattern as `orderby`,
      nil `E` when absent, only build the `if` when present. Good warm-up.
- [ ] **Optional `orderby X [ascending|descending]`** (`my-tests/two.go`, expected output
      `93 90 82 82`). Touches every stage again:
      - parser: optional contextual keywords `orderby`, `ascending`, `descending`
      - AST: `OrderBy Expr` (nil if absent), `Desc bool`
      - walker: visit `OrderBy` if non-nil
      - types2: check `OrderBy` inside the scope; require `allOrdered` (`types2/predicates.go:48`)
      - writer/reader: `w.optExpr` / `r.optExpr`, plus `w.Bool(Desc)` / `r.Bool()`
      - reader (the big part): one loop becomes three passes: filter (saving items + keys),
        stable sort by keys (hand-built insertion sort in IR), then project with `select`
- [x] `syntax/printer.go`: add a case so the AST can be printed. Needed for error messages
      that quote a whole query (e.g. `cannot use from x in xs select x count (value of type
      int) as []int value`); without it types2 panicked mid-check. Update it with every new
      clause.
- [ ] `syntax/positions.go` `EndPos`: add `case *FromExpr: m = n.A`, so the scope's recorded
      end is correct. Not required, since lookup doesn't use it.
- [ ] Cleanup in `from.go`: drop `(isFuncInst bool)` and fix the doc comment ("range
      statement" -> "query expression").
- [ ] More tests: non-bool `where`, `select num * 10`, query inside another function, `from`
      as an ordinary variable name.
