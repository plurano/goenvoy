/** Predicates for request URLs that reach an error. */

import go
import semmle.go.dataflow.GlobalValueNumbering
private import codeql.controlflow.SuccessorType
private import semmle.go.controlflow.ControlFlowGraphImpl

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

/** Holds if `text` is written at `at` as the user name of the URL `base`, and `after` is `base` with it. */
private predicate writesUserName(
  DataFlow::Node text, DataFlow::Node base, DataFlow::Node after, IR::Instruction at
) {
  exists(Field f, DataFlow::CallNode user, DataFlow::Node stored |
    DataFlow::localFlow(user, stored)
  |
    f.hasQualifiedName("net/url", "URL", "User") and
    writesText(stored, f, base, after) and
    at.(IR::WriteInstruction).writesField(_, f, stored.asInstruction()) and
    user.getTarget().hasQualifiedName("net/url", ["User", "UserPassword"]) and
    text = user.getArgument(0)
  )
}

/** Holds if `url` is read from or written to the `URL` field of `request`. */
private predicate hasRequestUrl(DataFlow::Node request, DataFlow::Node url) {
  exists(Field f | f.hasQualifiedName("net/http", "Request", "URL") |
    exists(DataFlow::FieldReadNode read |
      read = url and read.getField() = f and request = valueBehind(read.getBase())
    )
    or
    exists(DataFlow::Node base, DataFlow::Node after |
      writesText(url, f, base, after) and request = [base, after]
    )
  )
}

/** Holds if `p` is a parameter whose URL fields a write changes. */
private predicate writesUrlParam(DataFlow::ParameterNode p) {
  exists(DataFlow::Node base | DataFlow::localFlow(p, base) | writesUrl(_, base, _))
}

/** Holds if `text` is written at `at` to a part of the URL `base` that the error of Do repeats. */
private predicate writesUrl(DataFlow::Node text, DataFlow::Node base, IR::Instruction at) {
  // Why: a RawPath or RawFragment is printed only if it encodes the Path or Fragment, whose write counts
  exists(Field f |
    f.hasQualifiedName("net/url", "URL", ["Fragment", "Host", "Opaque", "Path", "RawQuery", "Scheme"]) and
    writesText(text, f, base, _) and
    at.(IR::WriteInstruction).writesField(_, f, text.asInstruction())
  )
  or
  // Why: the error hides the password, but not the user name
  writesUserName(text, base, _, at)
  or
  exists(DataFlow::CallNode call, DataFlow::ParameterNode p, DataFlow::ArgumentNode arg |
    writesUrlParam(p) and
    p.getRoot() = call.getACallee() and
    call = arg.getCall() and
    base = call.getArgument(p.getPosition()) and
    base = [arg, arg.getACorrespondingSyntacticArgument()] and
    text.(DataFlow::PostUpdateNode).getPreUpdateNode() = [arg, base] and
    at = call.asInstruction()
  )
}

/** Holds if `text` is written at `at` to a URL linked at `link` to the request variable `v`. */
private predicate writesUrlOf(
  DataFlow::Node text, SsaSourceVariable v, ControlFlow::Node link, IR::Instruction at
) {
  exists(DataFlow::Node req, DataFlow::Node url, DataFlow::Node base, DataFlow::Node origin |
    writesUrl(text, base, at) and
    hasRequestUrl(req, url) and
    DataFlow::localFlow(origin, url) and
    DataFlow::localFlow(origin, base)
  |
    req.asExpr() = v.getAReference() and link = req.asInstruction()
    or
    exists(IR::WriteInstruction w | w.writes(v, req.asInstruction()) and link = w)
  )
}

/** Holds if control passes from `link` to `node` without replacing `v`, on the way to a URL write. */
private predicate reachesUrlWrite(
  SsaSourceVariable v, ControlFlow::Node link, ControlFlow::Node node
) {
  writesUrlOf(_, v, link, _) and node = link
  or
  exists(ControlFlow::Node previous |
    reachesUrlWrite(v, link, previous) and keeps(previous, v, node) and not replaces(node, v)
  )
}

/** Holds if `text` is written at `at` into the URL held by `v`. */
private predicate writesCurrentUrl(DataFlow::Node text, SsaSourceVariable v, IR::Instruction at) {
  exists(ControlFlow::Node link | writesUrlOf(text, v, link, at) and reachesUrlWrite(v, link, at))
}

/** Holds if control passes from the URL write `at` of `v` to `node` without replacing `v`. */
private predicate afterUrlWrite(IR::Instruction at, SsaSourceVariable v, ControlFlow::Node node) {
  writesCurrentUrl(_, v, at) and keeps(at, v, node) and not replaces(node, v)
  or
  exists(ControlFlow::Node previous |
    afterUrlWrite(at, v, previous) and keeps(previous, v, node) and not replaces(node, v)
  )
}

/** Holds if a write puts `text` into the URL of `request`. */
predicate writesRequestUrl(DataFlow::Node text, DataFlow::Node request) {
  exists(Field f | f.hasQualifiedName("net/http", "Request", "URL") |
    writesText(text, f, _, request)
    or
    exists(DataFlow::FieldReadNode url |
      url.getField() = f and
      writesUrl(text, url, _) and
      request.(DataFlow::PostUpdateNode).getPreUpdateNode() = valueBehind(url.getBase())
    )
  )
  or
  exists(SsaSourceVariable v, IR::Instruction at | writesCurrentUrl(text, v, at) |
    request.asExpr() = v.getAReference() and
    afterUrlWrite(at, v, request.asInstruction())
    or
    exists(SsaUncertainWrite read, BasicBlock block, int i |
      read.definesAt(v, block, i) and
      holdsAfter(at, v, block.getNode(i), _)
    |
      DataFlow::localFlowStep(DataFlow::ssaNode(read), request) or
      nonNilStep(DataFlow::ssaNode(read), request)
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

/** Holds if text in `pred` is part of the text in `succ`. */
predicate textStep(DataFlow::Node pred, DataFlow::Node succ) {
  TaintTracking::localTaintStep(pred, succ)
  or
  // Why: a read of another field stays silent, so only the user name marks the whole URL
  writesUserName(pred, _, succ, _)
  or
  exists(DataFlow::MethodCallNode call |
    call.getTarget().hasQualifiedName("net/url", "Values", ["Set", "Add"]) and
    pred = call.getArgument(1) and
    succ.(DataFlow::PostUpdateNode).getPreUpdateNode() = call.getReceiver()
  )
  or
  // Why: a server accepts the hash or encoding of a credential in its place
  exists(DataFlow::CallNode call, string name | name = call.getTarget().getQualifiedName() |
    name.regexpMatch("(crypto|encoding)/.*\\.(Sum.*|EncodeToString)") and
    pred = call.getArgument(0) and
    succ = call.getResult()
  )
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

/** Holds if the variable `v` is in scope in `f`. */
private predicate sees(FuncDef f, SsaSourceVariable v) {
  f = v.getDeclaringFunction()
  or
  v.isCaptured() and sees(f.(FuncLit).getEnclosingFunction(), v)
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

/** Holds if the closure `f` was handed on before `node`, to code that can keep it and run it later. */
private predicate runsLater(FuncLit f, ControlFlow::Node node) {
  exists(Expr use |
    isClosure(f, use) and not isLocalUse(use) and node = IR::evalExprInstruction(use)
  )
  or
  exists(ControlFlow::Node previous | runsLater(f, previous) |
    node = previous.getASuccessor()
    or
    exists(CallExpr call | runs(call, node.(ControlFlow::EntryNode).getRoot()) |
      previous.getASuccessor() = IR::evalExprInstruction(call)
    )
    or
    exists(CallExpr call | runs(call, previous.(ControlFlow::ExitNode).getRoot()) |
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
private predicate updatesCaptured(DataFlow::Node pred, SsaSourceVariable v, IR::Instruction write) {
  v.isCaptured() and
  (
    exists(SsaExplicitWrite def |
      v = def.getSourceVariable() and
      write = def.getDefinition() and
      // Why: the definition, because a captured parameter has no right-hand side
      pred = DataFlow::ssaNode(def)
    )
    or
    exists(DataFlow::Node pre |
      pre = pred.(DataFlow::PostUpdateNode).getPreUpdateNode() and
      pre.asExpr() = v.getAReference() and
      write = pre.asInstruction()
    )
  )
}

/**
 * Holds if the captured variable `v` holds the value of `write` right after `node`. If `entered` is
 * true, `node` is in a closure that began to run with that value, so its end leads nowhere new.
 */
private predicate holdsAfter(
  IR::Instruction write, SsaSourceVariable v, ControlFlow::Node node, boolean entered
) {
  (
    updatesCaptured(_, v, write)
    or
    v.isCaptured() and writesCurrentUrl(_, v, write)
  ) and
  node = write and
  entered = false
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
  exists(
    IR::Instruction write, SsaUncertainWrite read, SsaSourceVariable v, BasicBlock block, int i
  |
    updatesCaptured(pred, v, write) and
    read.definesAt(v, block, i) and
    holdsAfter(write, v, block.getNode(i), _)
  |
    DataFlow::localFlowStep(DataFlow::ssaNode(read), succ) or
    nonNilStep(DataFlow::ssaNode(read), succ)
  )
}
