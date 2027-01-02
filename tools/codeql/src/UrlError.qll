/** Predicates for request URLs that reach an error. */

import go
import semmle.go.dataflow.GlobalValueNumbering
private import codeql.controlflow.SuccessorType
private import semmle.go.controlflow.ControlFlowGraphImpl
private import semmle.go.dataflow.internal.DataFlowPrivate as DataFlowPrivate

/** Holds if `call` is a `net/http` request constructor with URL argument `url`. */
predicate isRequestConstructor(DataFlow::CallNode call, DataFlow::Node url) {
  call.getTarget().hasQualifiedName("net/http", "NewRequestWithContext") and
  url = call.getArgument(2)
  or
  call.getTarget().hasQualifiedName("net/http", "NewRequest") and url = call.getArgument(1)
}

/** Holds if `call` derives a request that keeps the URL of `request`. */
predicate copiesRequest(DataFlow::MethodCallNode call, DataFlow::Node request) {
  call.getTarget().hasQualifiedName("net/http", "Request", ["WithContext", "Clone"]) and
  request = call.getReceiver()
}

/** Gets `node`, the value it updates, or the pointer it dereferences. */
private DataFlow::Node valueBehind(DataFlow::Node node) {
  result = node or
  result = valueBehind(node.(DataFlow::PostUpdateNode).getPreUpdateNode()) or
  result = valueBehind(node.(DataFlow::PointerDereferenceNode).getOperand())
}

/** Holds if `text` is written to field `f` of `base`, and `after` is `base` with that text. */
private predicate writesText(DataFlow::Node text, Field f, DataFlow::Node base, DataFlow::Node after) {
  exists(Write write, DataFlow::Node written |
    write.writesField(written, f, text) and
    base = valueBehind(written) and
    (
      after = written
      or
      // Why: the pointer to a struct literal
      after.(DataFlow::AddressOperationNode).getOperand() = written
    )
  )
}

/** Holds if `made` is the user part of a URL with the password `text`. */
predicate makesPassword(DataFlow::Node text, DataFlow::Node made) {
  exists(DataFlow::CallNode call | call.getTarget().hasQualifiedName("net/url", "UserPassword") |
    text = call.getArgument(1) and made = call.getResult()
  )
}

/** Holds if `t` is `url.URL` or a pointer to it. */
predicate isUrl(Type t) {
  t.hasQualifiedName("net/url", "URL") or
  t.(PointerType).getBaseType().hasQualifiedName("net/url", "URL")
}

/** Holds if `text` is written to the part `name` of the URL `base`, which the error of Do repeats. */
private predicate writesUrl(DataFlow::Node text, string name, DataFlow::Node base) {
  exists(Field f | f.hasQualifiedName("net/url", "URL", name) |
    name =
      [
        "Fragment", "Host", "Opaque", "Path", "RawFragment", "RawPath", "RawQuery", "Scheme", "User"
      ] and
    writesText(text, f, base, _)
  )
}

/** Holds if a write puts `text` into the URL of `request`. */
predicate writesRequestUrl(DataFlow::Node text, DataFlow::Node request) {
  exists(Field f | f.hasQualifiedName("net/http", "Request", "URL") |
    writesText(text, f, _, request)
    or
    exists(DataFlow::FieldReadNode url, DataFlow::Node base |
      url.getField() = f and
      writesUrl(text, _, base) and
      DataFlow::localFlow(url, base) and
      request.(DataFlow::PostUpdateNode).getPreUpdateNode() = valueBehind(url.getBase())
    )
  )
}

/** Holds if a value of the type of `node` cannot repeat a text. */
predicate holdsNoText(DataFlow::Node node) {
  exists(Type t | t = node.getType().getUnderlyingType() |
    t instanceof BoolType or t instanceof NumericType
  )
}

/**
 * Holds if `node` has a container or pointer type, other than `*http.Request` or `*url.URL`.
 */
predicate isContainer(DataFlow::Node node) {
  exists(Type t | t = node.getType().getUnderlyingType() |
    t instanceof StructType
    or
    t instanceof ArrayType
    or
    t instanceof SliceType
    or
    t instanceof MapType
    or
    t instanceof ChanType
    or
    t instanceof PointerType and
    not t.(PointerType).getBaseType().hasQualifiedName("net/http", "Request") and
    not t.(PointerType).getBaseType().hasQualifiedName("net/url", "URL")
  )
}

/**
 * Holds if taint, but not plain data flow, passes from `pred` to `succ`. The library makes the plain
 * steps itself and keeps the fields apart; made here, one use of a value would taint all its fields.
 */
predicate taintOnlyStep(DataFlow::Node pred, DataFlow::Node succ) {
  TaintTracking::localTaintStep(pred, succ) and not DataFlow::localFlowStep(pred, succ)
}

/** Holds if `text` is set as a query value, and `after` is the `url.Values` with it. */
private predicate setsQueryValue(DataFlow::Node text, DataFlow::Node after) {
  exists(DataFlow::MethodCallNode call |
    call.getTarget().hasQualifiedName("net/url", "Values", ["Set", "Add"]) and
    text = call.getArgument(1) and
    after.(DataFlow::PostUpdateNode).getPreUpdateNode() = call.getReceiver()
  )
}

/** Holds if text in `pred` is part of the text in `succ`. */
predicate textStep(DataFlow::Node pred, DataFlow::Node succ) {
  taintOnlyStep(pred, succ) and
  // Why: the error hides a password, but not the user name; the steps of the library inside the
  // function do not tell them apart
  not makesPassword(pred, succ) and
  not pred.(DataFlowPrivate::FlowSummaryNode)
      .getSummarizedCallable()
      .asFunction()
      .hasQualifiedName("net/url", "UserPassword")
  or
  setsQueryValue(pred, succ)
  or
  // Why: a server accepts the hash or encoding of a credential in its place
  exists(DataFlow::CallNode call, string name | name = call.getTarget().getQualifiedName() |
    name.regexpMatch("(crypto|encoding)/.*\\.(Sum.*|EncodeToString)") and
    pred = call.getArgument(0) and
    succ = call.getResult()
  )
}

/** Holds if `node` is an argument of a `fmt` function, which calls its method `String`. */
private predicate isFormatted(DataFlow::Node node) {
  exists(DataFlow::CallNode call | node = call.getASyntacticArgument() |
    call.getTarget().getPackage().getPath() = "fmt"
  )
}

/** Holds if the text that `call` formats begins with its first operand, and has it nowhere else. */
private predicate beginsWithOperand(DataFlow::CallNode call) {
  call.getTarget().hasQualifiedName("fmt", ["Sprint", "Sprintln"])
  or
  call.getTarget().hasQualifiedName("fmt", "Sprintf") and
  call.getArgument(0).getStringValue().regexpMatch("(?s)%[sv](?!.*\\[1\\]).*")
}

/** Holds if the first result of `f` begins with the URL or text in its first argument. */
private predicate keepsFirstArgument(Function f) {
  f.hasQualifiedName("net/url", ["JoinPath", "Parse", "ParseRequestURI"]) or
  f.hasQualifiedName("strings", ["TrimRight", "TrimSpace", "TrimSuffix"])
}

/** Holds if `call` resolves a full URL, visible in the same function, which takes nothing from the base. */
private predicate resolvesFullUrl(DataFlow::MethodCallNode call) {
  call.getTarget().hasQualifiedName("net/url", "URL", "ResolveReference") and
  exists(Write write, Field host, DataFlow::Node literal, DataFlow::AddressOperationNode made |
    host.hasQualifiedName("net/url", "URL", "Host") and
    write.writesField(literal, host, _) and
    made.getOperand() = literal and
    literal.asExpr() instanceof StructLit and
    DataFlow::localFlow(made, call.getArgument(0))
  )
  or
  call.getTarget().hasQualifiedName("net/url", "URL", "Parse") and
  call.getArgument(0).getStringValue().regexpMatch("([A-Za-z][A-Za-z0-9+.-]*:)?//.*")
}

/**
 * Holds if `succ` is a URL or text that begins with the URL or URL text `pred`. The error of Do
 * hides a password there, and nowhere else, so each step that is not listed here exposes it.
 */
predicate keepsUrlStart(DataFlow::Node pred, DataFlow::Node succ) {
  exists(DataFlow::MethodCallNode call | pred = call.getReceiver() and succ = call.getResult(0) |
    // Why: by name, because the receiver can be a `fmt.Stringer`
    call.getCalleeName() = "String"
    or
    call.getTarget()
        .hasQualifiedName("net/url", "URL", ["JoinPath", "MarshalBinary", "Parse", "ResolveReference"]) and
    not resolvesFullUrl(call)
  )
  or
  // Why: a full URL as the reference takes the place of the base URL
  exists(DataFlow::MethodCallNode call | pred = call.getArgument(0) and succ = call.getResult(0) |
    call.getTarget().hasQualifiedName("net/url", "URL", ["Parse", "ResolveReference"])
  )
  or
  exists(DataFlow::CallNode call | succ = call.getResult(0) |
    pred = call.getArgument(0) and
    (
      keepsFirstArgument(call.getTarget())
      or
      call.getTarget().hasQualifiedName("fmt", "Sprintf")
    )
    or
    pred = call.getImplicitVarargsArgument(0) and beginsWithOperand(call)
  )
  or
  exists(DataFlow::BinaryOperationNode joined | joined = succ |
    joined.getOperator() = "+" and pred = joined.getLeftOperand()
  )
  or
  exists(SliceExpr slice | succ.asExpr() = slice |
    pred.asExpr() = slice.getBase() and not exists(slice.getLow())
  )
  or
  TaintTracking::referenceStep([pred, pred.(DataFlow::PostUpdateNode).getPreUpdateNode()], succ)
}

/** Holds if `succ` holds the text of the URL or URL text `pred` where no user part can be. */
predicate exposesUrl(DataFlow::Node pred, DataFlow::Node succ) {
  textStep(pred, succ) and
  not keepsUrlStart(pred, succ) and
  // Why: the library has the steps inside a modeled function too, without the call; those of a
  // function with one input and result are made at the call as well, where it can be judged
  not exists(Function f | f = pred.(DataFlowPrivate::FlowSummaryNode).getSummarizedCallable().asFunction() |
    keepsFirstArgument(f) or
    f.hasQualifiedName("fmt", ["Sprint", "Sprintf", "Sprintln"]) or
    f.(Method).hasQualifiedName("net/url", "URL", "Parse") or
    f.(Method).hasQualifiedName("net/url", "Userinfo", "Username")
  ) and
  // Why: the other methods and fields of a URL, such as `RequestURI`, leave the password out
  (isUrl(pred.getType()) implies isFormatted(pred)) and
  // Why: the user name leaves the password out
  not exists(DataFlow::MethodCallNode call | pred = call.getReceiver() |
    call.getTarget().hasQualifiedName("net/url", "Userinfo", "Username")
  )
  or
  // Why: a part of another URL; the write keeps the fields apart, so the text changes before it
  exists(string name | writesUrl(succ, name, _) and name != "User") and pred = succ
}

/**
 * Holds if the function or method `name` of `qualifier`, a package path or a type such as
 * `example.com/pkg.Client`, returns errors without request data (redactors.model.yml).
 */
extensible predicate redactor(string qualifier, string name);

/** Holds if `f` is a configured redactor. */
predicate isRedactor(Function f) {
  exists(string qualifier, string name |
    redactor(qualifier, name) and f.hasQualifiedName(qualifier, name)
  )
}

/** Holds if `return f()` hands on `pred` as `succ`; the library has no such step to named results. */
predicate tailStep(DataFlow::Node pred, DataFlow::ResultNode succ) {
  succ.asInstruction() instanceof IR::ReadResultInstruction and
  exists(ReturnStmt ret | ret.getEnclosingFunction() = succ.getRoot() |
    pred = DataFlow::exprNode(ret.getExpr()).(DataFlow::CallNode).getResult(succ.getIndex())
  )
}

/** Holds if `test` compares `read`, a read of `v`, with nil. */
private predicate testsNil(EqualityTestExpr test, SsaSourceVariable v, Expr read) {
  read = test.getAnOperand() and
  read = v.getAReference() and
  test.getAnOperand() = Builtin::nil().getAReference()
}

/** Holds if control reaches `node` right after `test`, with a nil operand if `isNil` is true. */
private predicate startsBranch(ControlFlow::Node node, EqualityTestExpr test, boolean isNil) {
  testsNil(test, _, _) and
  (
    node.isAfterTrue(test) and isNil = test.getPolarity()
    or
    node.isAfterFalse(test) and isNil = test.getPolarity().booleanNot()
    or
    // Why: a case matches when the comparison equals the tag, which is true if left out
    not exists(ExpressionSwitchStmt s | s.getACase().getAnExpr().stripParens() = test |
      exists(s.getExpr()) and not s.getExpr().getBoolValue() = true
    ) and
    exists(MatchingSuccessor branch | node.isAfterValue(test, branch) |
      if branch.isMatch()
      then isNil = test.getPolarity()
      else isNil = test.getPolarity().booleanNot()
    )
  )
}

/** Holds if control passes from the non-nil branch of `test` to `node` without a write of `v`. */
private predicate afterNonNil(EqualityTestExpr test, SsaSourceVariable v, ControlFlow::Node node) {
  testsNil(test, v, _) and startsBranch(node, test, false)
  or
  exists(ControlFlow::Node previous |
    afterNonNil(test, v, previous) and
    not previous.(IR::Instruction).writes(v, _) and
    node = previous.getASuccessor()
  )
}

/** Holds if `node` reads a variable only to compare it with nil. */
predicate isNilTest(DataFlow::Node node) { testsNil(_, _, node.asExpr()) }

/** Holds if the value tested at `test` is read next at `succ` and can be other than nil there. */
private predicate nextNonNil(DataFlow::Node test, DataFlow::Node succ) {
  DataFlow::localFlowStep(test, succ) and
  exists(EqualityTestExpr e, SsaSourceVariable v | testsNil(e, v, test.asExpr()) |
    afterNonNil(e, v, succ.asInstruction()) or not startsBranch(_, e, _)
  )
}

/** Holds if the value of `pred` reaches the nil test at `test`, through other nil tests at most. */
private predicate reachesTest(DataFlow::Node pred, DataFlow::Node test) {
  isNilTest(test) and
  (
    DataFlow::localFlowStep(pred, test) and not isNilTest(pred)
    or
    exists(DataFlow::Node previous | reachesTest(pred, previous) and nextNonNil(previous, test))
  )
}

/** Holds if the value of `pred` is read at `succ`, after nil tests that it can pass as an error. */
predicate nonNilStep(DataFlow::Node pred, DataFlow::Node succ) {
  exists(DataFlow::Node test |
    reachesTest(pred, test) and nextNonNil(test, succ) and not isNilTest(succ)
  )
}

/** Holds if the captured variable `v` is in scope in `f`. */
private predicate sees(FuncDef f, SsaSourceVariable v) {
  v.isCaptured() and
  (f = v.getDeclaringFunction() or sees(f.(FuncLit).getEnclosingFunction(), v))
}

/** Holds if control passes from `node` to `succ` without a write of `v` or a sign that it is nil. */
private predicate keeps(ControlFlow::Node node, SsaSourceVariable v, ControlFlow::Node succ) {
  sees(node.getRoot(), v) and
  exists(SuccessorType t | succ = node.getASuccessor(t) |
    // Why: each call can panic, and that way out would keep every write
    not t instanceof ExceptionSuccessor or
    not node = IR::evalExprInstruction(any(CallExpr call | not call.getTarget().mustPanic()))
  ) and
  not succ.(IR::Instruction).writes(v, _) and
  not exists(EqualityTestExpr test | testsNil(test, v, _) and startsBranch(succ, test, true))
}

/** Holds if the closure `f` is the value of `use`, also through copies in variables and fields. */
private predicate isClosure(FuncLit f, Expr use) {
  use = f
  or
  exists(Expr previous | isClosure(f, previous) |
    DataFlow::localFlow(DataFlow::exprNode(previous), DataFlow::exprNode(use))
    or
    exists(IR::WriteInstruction write | write.getRhs() = IR::evalExprInstruction(previous) |
      exists(Variable v |
        v.getScope() instanceof PackageScope or v.(SsaSourceVariable).isCaptured()
      |
        write.writes(v, _) and use = v.getAReference()
      )
      or
      exists(Field field | write.writesField(_, field, _) and use = field.getARead().asExpr())
    )
  )
}

/** Holds if `call` is in `f`, or in a closure that runs there. */
private predicate isIn(CallExpr call, FuncDef f) {
  f = call.getEnclosingFunction()
  or
  exists(CallExpr outer | runs(outer, call.getEnclosingFunction()) and isIn(outer, f))
}

/** Holds if `call` runs the closure `f`: it calls `f`, is passed it, or calls code that runs it. */
private predicate runs(CallExpr call, FuncLit f) {
  isClosure(f, [call.getCalleeExpr(), call.getAnArgument()])
  or
  exists(CallExpr inner | runs(inner, f) | isIn(inner, call.getTarget().getFuncDecl()))
}

/** Holds if `use` only calls a closure or copies it to a local variable, which is not a result. */
private predicate isLocalUse(Expr use) {
  exists(CallExpr call | use = call.getCalleeExpr() and not call = any(GoStmt s).getCall())
  or
  exists(IR::WriteInstruction write, SsaSourceVariable v |
    write.writes(v, _) and
    not v instanceof ResultVariable and
    write.getRhs() = IR::evalExprInstruction(use)
  )
}

/** Gets the outermost function around `f`, or `f`. Only code in it sees the variables that `f` captures. */
private FuncDef outermost(FuncDef f) {
  if exists(f.(FuncLit).getEnclosingFunction())
  then result = outermost(f.(FuncLit).getEnclosingFunction())
  else result = f
}

/** Holds if `use` hands on the closure `f`, which captures a variable, to code that can keep it. */
private predicate handsOn(FuncLit f, Expr use) {
  isClosure(f, use) and
  not isLocalUse(use) and
  exists(SsaSourceVariable v | sees(f, v) and v.getDeclaringFunction() != f)
}

/** Holds if `call` runs the closure `f`, and both are in the outermost function `outer`. */
private predicate runsWithin(CallExpr call, FuncLit f, FuncDef outer) {
  runs(call, f) and outer = outermost(f) and outer = outermost(call.getEnclosingFunction())
}

/**
 * Holds if the closure `f` was handed on before `node`, to code that can keep it and run it later.
 * Covers only nodes in the outermost function of `f`: a pair for each node of the program is slow.
 */
private predicate runsLater(FuncLit f, ControlFlow::Node node) {
  exists(Expr use |
    handsOn(f, use) and
    node = IR::evalExprInstruction(use) and
    outermost(node.getRoot()) = outermost(f)
  )
  or
  // Why: code elsewhere can run another closure of the function after it got `f`
  exists(CallExpr call, FuncLit other |
    handsOn(f, _) and
    runs(call, other) and
    outermost(other) = outermost(f) and
    outermost(call.getEnclosingFunction()) != outermost(f) and
    node.(ControlFlow::EntryNode).getRoot() = other
  )
  or
  exists(ControlFlow::Node previous | runsLater(f, previous) |
    node = previous.getASuccessor()
    or
    exists(CallExpr call |
      runsWithin(call, node.(ControlFlow::EntryNode).getRoot(), outermost(f)) and
      previous.getASuccessor() = IR::evalExprInstruction(call)
    )
    or
    exists(CallExpr call |
      runsWithin(call, previous.(ControlFlow::ExitNode).getRoot(), outermost(f)) and
      node = IR::evalExprInstruction(call)
    )
  )
}

/** Holds if the closure `f`, which writes `v`, can get to `node` without a write or nil test of it. */
private predicate unwritten(FuncLit f, SsaSourceVariable v, ControlFlow::Node node) {
  node.(ControlFlow::EntryNode).getRoot() = f and
  v.getDeclaringFunction() != f and
  any(IR::Instruction write | write.writes(v, _)).getRoot() = f
  or
  exists(ControlFlow::Node previous | unwritten(f, v, previous) and keeps(previous, v, node))
}

/** Holds if `callee` is the closure `f`, or a variable that is set only once, to `f`, and has no pointer to it. */
private predicate isOnly(FuncLit f, Expr callee) {
  callee = f
  or
  exists(SsaSourceVariable v | callee = v.getAReference() and not v.mayHaveIndirectReferences() |
    unique(IR::WriteInstruction w | w.writes(v, _)).getRhs() = IR::evalExprInstruction(f)
  )
}

/** Holds if `node` calls a closure, also as deferred, that always replaces the value of `v`. */
private predicate replaces(ControlFlow::Node node, SsaSourceVariable v) {
  exists(FuncLit f, CallExpr call |
    isOnly(f, call.getCalleeExpr()) and
    node = IR::evalExprInstruction(call) and
    not call = any(GoStmt s).getCall() and
    unwritten(f, v, _) and
    not unwritten(f, v, any(ControlFlow::ExitNode exit))
  )
}

/** Holds if `pred` sets or updates the captured variable `v` at `write`. */
private predicate updatesCaptured(DataFlow::Node pred, IR::Instruction write, SsaSourceVariable v) {
  v.isCaptured() and
  (
    exists(SsaExplicitWrite def |
      v = def.getSourceVariable() and
      write = def.getDefinition() and
      // Why: the definition, because a captured parameter has no right-hand side
      pred = DataFlow::ssaNode(def)
    )
    or
    write = pred.(DataFlow::PostUpdateNode).getPreUpdateNode().asInstruction() and
    write.reads(v)
  )
}

/**
 * Holds if the captured variable `v` holds the value of `write` right after `node`. If `entered` is
 * true, `node` is in a closure that began to run with that value, so its end leads nowhere new.
 */
private predicate holdsAfter(
  IR::Instruction write, SsaSourceVariable v, ControlFlow::Node node, boolean entered
) {
  updatesCaptured(_, write, v) and node = write and entered = false
  or
  exists(ControlFlow::Node previous |
    holdsAfter(write, v, previous, entered) and keeps(previous, v, node) and not replaces(node, v)
  )
  or
  exists(ControlFlow::Node previous, FuncLit f |
    holdsAfter(write, v, previous, _) and node.(ControlFlow::EntryNode).getRoot() = f
  |
    entered = true and
    exists(CallExpr call | runs(call, f) | keeps(previous, v, IR::evalExprInstruction(call)))
    or
    entered = true and runsLater(f, previous)
  )
  or
  exists(FuncLit f, CallExpr call, boolean panics | runs(call, f) and leaves(write, v, f, panics) |
    entered = false and
    // Why: other code that runs the closure can recover
    (panics = false or not isOnly(f, call.getCalleeExpr())) and
    node = IR::evalExprInstruction(call)
    or
    entered = false and
    panics = true and
    node = IR::evalExprInstruction(call).getASuccessor(any(ExceptionSuccessor e))
  )
  or
  // Why: code that is not seen can run a stored closure at any time from here on
  exists(FuncLit f, Expr use | leaves(write, v, f, _) and isClosure(f, use) |
    not isLocalUse(use) and
    not use = any(CallExpr call).getAnArgument() and
    node = IR::evalExprInstruction(use) and
    entered = false
  )
}

/** Holds if `v` holds the value of `write`, made while `f` runs, when `f` ends, or panics. */
private predicate leaves(IR::Instruction write, SsaSourceVariable v, FuncLit f, boolean panics) {
  exists(ControlFlow::Node exit | holdsAfter(write, v, exit, false) and exit.getRoot() = f |
    exit instanceof CfgImpl::ControlFlow::NormalExitNode and panics = false
    or
    exit instanceof CfgImpl::ControlFlow::ExceptionalExitNode and panics = true
  ) and
  v.getDeclaringFunction() != f
}

/** Holds if the value that `pred` writes to a captured variable can be read at `succ`. */
predicate captureStep(DataFlow::Node pred, DataFlow::Node succ) {
  exists(IR::Instruction write, SsaSourceVariable v |
    updatesCaptured(pred, write, v) and
    succ.asInstruction().reads(v) and
    holdsAfter(write, v, succ.asInstruction(), _)
  )
}
