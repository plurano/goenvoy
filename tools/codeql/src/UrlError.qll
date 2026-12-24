/** Predicates for request URLs that reach an error. */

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
  exists(DataFlow::MethodCallNode call |
    call.getTarget().hasQualifiedName("net/url", "Values", ["Set", "Add"]) and
    pred = call.getArgument(1) and
    succ.(DataFlow::PostUpdateNode).getPreUpdateNode() = call.getReceiver()
  )
  or
  // Why: a server accepts the hash or encoding of a credential in its place
  exists(DataFlow::CallNode call, string name | name = call.getTarget().getQualifiedName() |
    name.regexpMatch("(crypto|encoding)/.*\\.(Sum.*|EncodeToString)") and
    pred = call.getArgument(0) and succ = call.getResult()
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
