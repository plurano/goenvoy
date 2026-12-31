/**
 * @name Credential in a transport error
 * @description The error of http.Client.Do repeats the request URL and any credential in it.
 * @kind problem
 * @problem.severity error
 * @precision high
 * @id go/credential-url-in-do-error
 * @tags security
 *       external/cwe/cwe-209
 *       external/cwe/cwe-532
 */

import UrlError
import semmle.go.StringOps

newtype TState =
  TText() or
  TRequest() or
  TError()

/** Holds if `node` holds the method `Do` of a client, as `do` does after `do := client.Do`. */
predicate holdsDo(DataFlow::Node node) {
  node.(DataFlow::MethodReadNode).getMethod().hasQualifiedName("net/http", "Client", "Do")
  or
  exists(DataFlow::Node previous | holdsDo(previous) |
    captureStep(previous, node) or DataFlow::localFlowStep(previous, node)
  )
}

/** Holds if `call` sends `request` and repeats its URL in the error, which is result 1. */
predicate sendsRequest(DataFlow::CallNode call, DataFlow::Node request) {
  request = call.getArgument(0) and
  (
    call.getTarget().(Method).hasQualifiedName("net/http", "Client", "Do") or
    holdsDo(call.getCalleeNode())
  )
}

/** Holds if a return statement hands out `node`. */
predicate isReturned(DataFlow::Node node) {
  exists(ReturnStmt ret | node.asExpr() = ret.getAnExpr())
  or
  // Why: `return client.Do(req)` names no single result
  exists(ReturnStmt ret |
    node = DataFlow::exprNode(ret.getExpr()).(DataFlow::CallNode).getResult(_)
  )
  or
  exists(ReturnStmt ret | ret.getNumExpr() = 0 |
    node.(DataFlow::ResultNode).getRoot() = ret.getEnclosingFunction()
  )
}

/** Holds if a field named `name` holds a credential. */
bindingset[name]
predicate isCredentialName(string name) {
  // Why: case marks word starts in camelCase, so (?i:...) covers only the credential part
  name.regexpMatch("(?!((\\w*_)?|\\w*[a-z0-9](?=[A-Z]))([Pp]age|[Cc]ursor|[Cc]ontinuation|[Ss]ync)_?[Tt]oken$)\\w*(?i:api_?key|password|passwd|secret|token)")
}

/** Holds if `t` is `url.URL` or a pointer to it. */
predicate isUrl(Type t) {
  t.hasQualifiedName("net/url", "URL") or
  t.(PointerType).getBaseType().hasQualifiedName("net/url", "URL")
}

/** Holds if `node` is an interface or type parameter whose method `String` is called, as for a URL in a `fmt.Stringer`. */
predicate isInterfaceString(DataFlow::Node node) {
  exists(DataFlow::MethodCallNode call | node = call.getReceiver() |
    call.getCalleeName() = "String" and
    // Why: the underlying type of a type parameter is its interface
    node.getType().getUnderlyingType() instanceof InterfaceType
  )
}

/** Holds if a call copies `node`, an argument, to a result or into its receiver, as a library function with a model does. */
predicate isCopiedArgument(DataFlow::Node node) {
  exists(DataFlow::CallNode call | node = call.getASyntacticArgument() |
    TaintTracking::localTaintStep(node, call.getAResult())
    or
    exists(DataFlow::PostUpdateNode written |
      TaintTracking::localTaintStep(node, written) and
      written.getPreUpdateNode() = call.getReceiver()
    )
  )
}

/** Holds if `node` is a URL that a format call prints in Go syntax, which shows raw fields that `String` omits. */
predicate isRawUrlFormatOperand(DataFlow::Node node) {
  exists(StringOps::Formatting::Range format, DataFlow::CallNode call, StringLit literal |
    call.getTarget() = format and
    literal = call.getArgument(format.getFormatStringIndex()).asExpr() and
    literal.getStringValue().regexpMatch("(?s).*(%#v|%\\+#v|%#\\+v).*") and
    node = call.getAnImplicitVarargsArgument() and
    isUrl(node.getType())
  )
}

/** Holds if the code writes a value to `f` that an error or a log can repeat. */
predicate isTextField(Field f) {
  any(Write w).writesField(_, f, _) and
  // Why: `writesUserName` follows the user name, and `writesUrl` tells why the raw fields do not count
  not f.hasQualifiedName("net/url", "URL", ["RawFragment", "RawPath", "User"]) and
  not exists(Type t | t = f.getType().getUnderlyingType() |
    t instanceof BoolType or t instanceof NumericType or t instanceof SignatureType
  )
}

module CredentialConfig implements DataFlow::StateConfigSig {
  class FlowState = TState;

  predicate isSource(DataFlow::Node node, FlowState state) {
    state = TText() and
    isCredentialName(node.(DataFlow::FieldReadNode).getFieldName())
  }

  predicate isSink(DataFlow::Node node, FlowState state) {
    state = TError() and
    (
      isReturned(node)
      or
      exists(DataFlow::CallNode call | node = call.getASyntacticArgument() |
        call.getTarget().getPackage().getPath() = ["log", "log/slog"]
        or
        // Why: one with a result is taken for a redactor or a check, so a pass-through is missed
        exists(Expr callee | callee = call.getCall().getCalleeExpr() |
          [callee, callee.(SelectorExpr).getSelector()].(Ident).refersTo(any(Variable v)) and
          callee.getType().getUnderlyingType().(SignatureType).getNumResult() = 0
        )
      )
    )
  }

  predicate isBarrier(DataFlow::Node node) {
    holdsNoText(node)
    or
    // Why: `captureStep` orders this flow but drops contents, so containers keep the library's
    node = DataFlow::ssaNode(any(SsaUncertainWrite u)) and not isContainer(node)
    or
    isRedactor(node.(DataFlow::CallNode).getTarget())
    or
    // Why: reads follow each other in the data flow, so the parameter is the barrier, not the argument
    exists(Function f | isRedactor(f) | node = DataFlow::parameterNode(f.getParameter(_)))
    or
    // Why: `nonNilStep` leads past the test to the uses that a non-nil value reaches
    isNilTest(node) and
    not isContainer(node) and
    // Why: `nonNilStep` drops the fields of a URL, and one of them holds the credential
    not node.getType().(PointerType).getBaseType().hasQualifiedName("net/url", "URL")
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

  // Why: a pair of each argument with each field of all packages makes the scan of the tree time out
  predicate allowImplicitRead(DataFlow::Node node, DataFlow::ContentSet c) {
    // Why: a call such as u.String() reads the fields of the URL, and only those
    (
      (
        node = any(DataFlow::ArgumentNode arg).getACorrespondingSyntacticArgument() or
        captureStep(node, _)
      ) and
      isUrl(node.getType())
      or
      isInterfaceString(node)
    ) and
    exists(Field f | f = c.asOneContent().(DataFlow::FieldContent).getField() |
      f.hasQualifiedName("net/url", "URL", _) and
      (
        isTextField(f)
        or
        isRawUrlFormatOperand(node) and
        f.hasQualifiedName("net/url", "URL", ["RawPath", "RawFragment"])
      )
    )
    or
    (
      isSink(node, _)
      or
      writesRequestUrl(node, _)
      or
      isCopiedArgument(node)
      or
      // Why: the operands of fmt.Errorf arrive as one slice, each operand is read as well
      node = any(DataFlow::ImplicitVarargsSlice slice).getCallNode().getAnImplicitVarargsArgument()
      or
      // Why: interface barriers stay, and an interface has no sibling fields
      (captureStep(node, _) or nonNilStep(node, _)) and
      node.getType().getUnderlyingType() instanceof InterfaceType
    ) and
    (
      c.asOneContent() instanceof DataFlow::ArrayContent
      or
      exists(Field f | f = c.asOneContent().(DataFlow::FieldContent).getField() |
        isTextField(f) and
        // Why: a client passed to an option holds its password, and its base URL would count as one too
        not (
          isSink(node, _) and isCredentialName(f.getName()) and
          not f.getType() instanceof ErrorType and
          not f.getType().getUnderlyingType() instanceof InterfaceType
        )
      )
      or
      c.asOneContent() instanceof DataFlow::MapValueContent
      or
      c.asOneContent() instanceof DataFlow::PointerContent
      or
      // Why: a logged channel prints an address
      isReturned(node) and c.asOneContent() instanceof DataFlow::CollectionContent
    )
  }

  predicate isAdditionalFlowStep(
    DataFlow::Node pred, FlowState predState, DataFlow::Node succ, FlowState succState
  ) {
    predState = succState and
    (captureStep(pred, succ) or nonNilStep(pred, succ) or tailStep(pred, succ))
    or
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
      taintOnlyStep(pred, succ)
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
