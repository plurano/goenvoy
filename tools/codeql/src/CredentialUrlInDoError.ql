/**
 * @name Credential in a transport error
 * @description The error of http.Client.Do repeats the request URL, so a credential in that URL
 *              reaches the returned or logged error.
 * @kind problem
 * @problem.severity error
 * @precision high
 * @id go/credential-url-in-do-error
 * @tags security
 *       external/cwe/cwe-209
 *       external/cwe/cwe-532
 */

import UrlError

newtype TState =
  TText() or
  TRequest() or
  TError()

/** Holds if `node` is an unchanged parameter: its caller holds the finding. */
predicate fromParameter(DataFlow::Node node) {
  DataFlow::localFlow(any(DataFlow::ParameterNode p), node)
}

/** Holds if `call` sends `request` and repeats its URL in the error, which is result 1. */
predicate sendsRequest(DataFlow::MethodCallNode call, DataFlow::Node request) {
  call.getTarget().hasQualifiedName("net/http", "Client", "Do") and request = call.getArgument(0)
}

/** Holds if a return statement hands out `node`. */
predicate isReturned(DataFlow::Node node) {
  exists(ReturnStmt ret | node.asExpr() = ret.getAnExpr())
  or
  // Why: `return client.Do(req)` and a bare `return` name no single result expression
  exists(ReturnStmt ret, FuncDef f |
    ret.getEnclosingFunction() = f and
    node.(DataFlow::ResultNode).getRoot() = f and
    ret.getNumExpr() < f.getType().getNumResult()
  )
}

module CredentialConfig implements DataFlow::StateConfigSig {
  class FlowState = TState;

  predicate isSource(DataFlow::Node node, FlowState state) {
    state = TText() and
    node.(DataFlow::FieldReadNode)
        .getFieldName()
        .regexpMatch("(?i)(?!\\w*(page|cursor|continuation|sync)_?token)\\w*(api_?key|password|passwd|secret|token)")
  }

  predicate isSink(DataFlow::Node node, FlowState state) {
    state = TError() and
    (
      // Why: an error built in the return statement is reported at its argument
      isReturned(node) and not fromParameter(node) and not buildsError(node)
      or
      exists(DataFlow::CallNode call | node = call.getASyntacticArgument() |
        buildsError(call) and not fromParameter(node)
        or
        call.getTarget().getPackage().getPath() = ["log", "log/slog"]
        or
        // Why: a function value, such as a logger hook
        exists(Expr callee | callee = call.getCall().getCalleeExpr() |
          [callee, callee.(SelectorExpr).getSelector()].(Ident).refersTo(any(Variable v))
        )
      )
    )
  }

  predicate isBarrier(DataFlow::Node node) {
    holdsNoText(node)
    or
    redactor(node.(DataFlow::CallNode).getCalleeName())
    or
    // Why: reads follow each other in the data flow, so the parameter is the barrier, not the argument
    exists(FuncDef f | redactor(f.getName()) | node = DataFlow::parameterNode(f.getAParameter()))
    or
    // Why: `nonNilStep` leads past the test to the uses that a non-nil error reaches
    isNilTest(node)
    or
    // Why: `captureStep` replaces the unordered flow through a captured variable
    node = DataFlow::ssaNode(any(SsaUncertainWrite u))
    or
    // Why: the cause inside the *url.Error of Do holds no URL
    node.(DataFlow::FieldReadNode).getField().hasQualifiedName("net/url", "Error", ["Err", "Op"])
    or
    exists(DataFlow::CallNode unwrap, DataFlow::CallNode send |
      node = unwrap.getResult() and
      unwrap.getTarget().hasQualifiedName("errors", "Unwrap") and
      sendsRequest(send, _) and
      DataFlow::localFlow(send.getResult(1), unwrap.getArgument(0))
    )
  }

  predicate isAdditionalFlowStep(
    DataFlow::Node pred, FlowState predState, DataFlow::Node succ, FlowState succState
  ) {
    predState = TText() and succState = TText() and textStep(pred, succ)
    or
    predState = TText() and
    succState = TRequest() and
    (
      exists(DataFlow::CallNode call |
        isRequestConstructor(call, pred) and succ = call.getResult(0)
      )
      or
      writesRequestUrl(pred, succ)
    )
    or
    predState = TRequest() and succState = TRequest() and copiesRequest(succ, pred)
    or
    predState = TRequest() and
    succState = TError() and
    exists(DataFlow::CallNode call | sendsRequest(call, pred) and succ = call.getResult(1))
    or
    predState = TError() and
    succState = TError() and
    (
      TaintTracking::localTaintStep(pred, succ)
      or
      nonNilStep(pred, succ)
      or
      captureStep(pred, succ)
      or
      exists(DataFlow::CallNode call |
        buildsError(call) and pred = call.getASyntacticArgument() and succ = call.getResult()
      )
      or
      // Why: the literal that holds the error is returned in its place
      exists(StructLit literal |
        pred.asExpr() = literal.getAnElement().stripParens() or
        pred.asExpr() = literal.getAnElement().(KeyValueExpr).getValue()
      |
        succ.asExpr() = literal or
        succ.(DataFlow::AddressOperationNode).getOperand().asExpr() = literal
      )
      or
      exists(DataFlow::MethodCallNode call |
        call.getCalleeName() = "Error" and pred = call.getReceiver() and succ = call.getResult()
      )
    )
  }
}

module CredentialFlow = DataFlow::GlobalWithState<CredentialConfig>;

from DataFlow::Node source, DataFlow::Node sink
where CredentialFlow::flow(source, sink)
select sink, "This error repeats a request URL that holds $@.", source, "a credential"
