/** Shared parts of the queries for request URLs that reach an error. */

import go
import semmle.go.dataflow.GlobalValueNumbering

/** Holds if `call` is a `net/http` request constructor with URL argument `url`. */
predicate isRequestConstructor(DataFlow::CallNode call, DataFlow::Node url) {
  call.getTarget().hasQualifiedName("net/http", "NewRequestWithContext") and
  url = call.getArgument(2)
  or
  call.getTarget().hasQualifiedName("net/http", "NewRequest") and url = call.getArgument(1)
}

/** Holds if `call` builds an error from its arguments. */
predicate buildsError(DataFlow::CallNode call) {
  call.getTarget().hasQualifiedName("fmt", "Errorf") or
  call.getTarget().hasQualifiedName("errors", ["New", "Join"])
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
    // a literal has no node after the update
    (
      after = written or
      after.(DataFlow::AddressOperationNode).getOperand() = written or
      after.(DataFlow::PostUpdateNode).getPreUpdateNode() = base
    )
  )
}

/** Holds if `text` is written to a part of the URL `base` that the error of Do repeats. */
private predicate writesUrl(DataFlow::Node text, DataFlow::Node base, DataFlow::Node after) {
  exists(Field f | writesText(text, f, base, after) |
    f.hasQualifiedName("net/url", "URL", ["Host", "Opaque", "Path", "RawPath", "RawQuery"])
  )
}

/** Holds if a write puts `text` into the URL of `request`. */
predicate writesRequestUrl(DataFlow::Node text, DataFlow::Node request) {
  exists(Field f | f.hasQualifiedName("net/http", "Request", "URL") |
    writesText(text, f, _, request)
    or
    exists(DataFlow::FieldReadNode url, DataFlow::Node base |
      url.getField() = f and
      writesUrl(text, base, _) and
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

/** Holds if text in `pred` is part of the text in `succ`. */
predicate textStep(DataFlow::Node pred, DataFlow::Node succ) {
  TaintTracking::localTaintStep(pred, succ)
  or
  writesUrl(pred, _, succ)
  or
  exists(DataFlow::MethodCallNode call |
    call.getTarget().hasQualifiedName("net/url", "Values", ["Set", "Add"]) and
    pred = call.getArgument(1) and
    succ.(DataFlow::PostUpdateNode).getPreUpdateNode() = call.getReceiver()
  )
}

/**
 * Holds if functions and methods called `name` return errors without request data. The rows are
 * configuration of the analyzed repository.
 */
extensible predicate redactor(string name);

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

/** Holds if the captured variable `v`, written at `write`, still holds that value at `node`. */
private predicate stillHolds(IR::Instruction write, SsaSourceVariable v, ControlFlow::Node node) {
  v.isCaptured() and write.writes(v, _) and node = write
  or
  exists(ControlFlow::Node previous |
    stillHolds(write, v, previous) and
    node = previous.getASuccessor() and
    not node.(IR::Instruction).writes(v, _) and
    not exists(EqualityTestExpr test | testsNil(test, v, _) and startsBranch(node, test, true))
  )
}

/** Holds if the value that `pred` writes to a captured variable can be read at `succ`. */
predicate captureStep(DataFlow::Node pred, DataFlow::Node succ) {
  exists(
    SsaExplicitWrite write, SsaUncertainWrite read, SsaSourceVariable v, BasicBlock block, int i
  |
    v = write.getSourceVariable() and
    read.definesAt(v, block, i) and
    pred = DataFlow::instructionNode(write.getDefinition().(IR::WriteInstruction).getRhs()) and
    (
      DataFlow::localFlowStep(DataFlow::ssaNode(read), succ) or
      nonNilStep(DataFlow::ssaNode(read), succ)
    )
  |
    stillHolds(write.getDefinition(), v, block.getNode(i))
    or
    write.getBasicBlock().getScope() != block.getScope() and
    (
      write.getBasicBlock().getScope() != v.getDeclaringFunction()
      or
      // Why: the closure exists while the value is held, or existed before the write
      exists(ControlFlow::Node closure | closure = IR::evalExprInstruction(block.getScope()) |
        stillHolds(write.getDefinition(), v, closure) or
        closure.getASuccessor+() = write.getDefinition()
      )
    )
  )
}
