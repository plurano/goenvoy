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

newtype TState =
  TText() or
  // A URL, or its text, with the credential as the password, which the error of Do hides
  TMasked() or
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

/** Holds if `node` holds a function that prints to the standard output, as `p` does after `p := fmt.Println`. */
predicate holdsPrinter(DataFlow::Node node) {
  exists(Function f | f.hasQualifiedName("fmt", ["Print", "Printf", "Println"]) | node = f.getARead())
  or
  exists(DataFlow::Node previous | holdsPrinter(previous) |
    DataFlow::localFlowStep(previous, node)
    or
    // Why: local flow does not pass these variables, so any write counts
    exists(Write write, Variable v | write.writes(v, previous) and node = v.getARead() |
      v.getScope() instanceof PackageScope or v.(SsaSourceVariable).isCaptured()
    )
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

/** Holds if the code changes a part of the value in `f`, as `o.f.Err = err` and `o.f[0] = err` do. */
predicate isPartWritten(Field f) {
  // Why: no `writesField` finds a struct held by value, nor a slice, map or pointer that a decoder filled
  exists(DataFlow::PostUpdateNode written |
    f = written.getPreUpdateNode().(DataFlow::FieldReadNode).getField()
  )
}

/** Holds if the code writes a value to `f` that an error or a log can repeat. */
predicate isTextField(Field f) {
  (any(Write w).writesField(_, f, _) or isPartWritten(f)) and
  // Why: `writesUserinfo` follows the user name and the password, and the error hides only the latter
  not f.hasQualifiedName("net/url", "URL", "User") and
  not exists(Type t | t = f.getType().getUnderlyingType() |
    t instanceof BoolType or t instanceof NumericType or t instanceof SignatureType
  )
}

/** Holds if `t` is declared in the scanned code, or the code writes one of its text fields. */
predicate isUsedType(DefinedType t) {
  exists(t.getEntity().getDeclaration())
  or
  exists(string name, Field f | t.getUnderlyingType().(StructType).hasOwnField(_, name, _, _) |
    isTextField(f) and f.getName() = name and f.getPackage() = t.getPackage()
  )
}

/** Holds if `t` accepts a value of any type. */
predicate isOpen(Type t) { not t.(InterfaceType).hasMethod(_, _) and t instanceof InterfaceType }

/** Holds if the code has a literal of the unnamed struct type `s`, which gets methods from an embedded field. */
predicate isUnnamedWithMethods(StructType s) {
  exists(StructLit lit | lit.getType() = s) and s.hasOwnField(_, _, _, true)
}

/** Gets a type of the scanned code, or a pointer to one, that can implement the interface `t`. */
pragma[nomagic]
Type getAnImplementer(InterfaceType t) {
  not isOpen(t) and
  (
    // Why: a pointer has the methods of its base type too, and `getAPart` leads on to that type
    isUsedType(result.(PointerType).getBaseType()) and
    result.implements(t)
    or
    // Why: the library finds no methods of an unnamed struct, so each one counts
    isUnnamedWithMethods([result, result.(PointerType).getBaseType()])
  )
}

/** Gets a type that a value of type `t` can contain: its underlying type, an element, a pointee, a field or an implementer. */
Type getAPart(Type t) {
  result = t.getUnderlyingType() or
  result = t.(PointerType).getBaseType() or
  result = t.(ArrayType).getElementType() or
  result = t.(SliceType).getElementType() or
  result = t.(MapType).getValueType() or
  result = t.(ChanType).getElementType() or
  result = getAnImplementer(t) or
  t.(StructType).hasOwnField(_, _, result, _)
}

/** Holds if a value of type `t` can contain a value of any type. */
predicate holdsAny(Type t) { isOpen(t) or holdsAny(getAPart(t)) }

/** Holds if a value of type `t` can contain a field named `name`, and not a value of any type. */
predicate holdsFieldName(Type t, string name) {
  not holdsAny(t) and
  (t.(StructType).hasOwnField(_, name, _, _) or holdsFieldName(getAPart(t), name))
}

/** Holds if a value of type `t` can contain the text field `f`. */
pragma[nomagic]
predicate canHoldText(Type t, Field f) {
  isTextField(f) and
  (holdsAny(t) or holdsFieldName(t, f.getName()))
}

/** Holds if the code has a value of the pointer type `p`, and tracked text can be stored behind it. */
predicate isTextPointer(PointerType p) {
  exists(DataFlow::Node n | n.getType() = p) and
  // Why: most structs of the code hold a decoded response, which the code never writes to
  not exists(DefinedType t | t = p.getBaseType() |
    exists(t.getEntity().getDeclaration()) and
    t.getUnderlyingType() instanceof StructType and
    not exists(string name, Field f |
      t.getUnderlyingType().(StructType).hasOwnField(_, name, _, _)
    |
      isTextField(f) and f.getName() = name
    )
  )
}

/** Holds if a value of type `t` can contain a pointer of type `p`, and not a value of any type. */
predicate holdsPointer(Type t, PointerType p) {
  isTextPointer(p) and
  not holdsAny(t) and
  (p = t or holdsPointer(getAPart(t), p))
}

/** Holds if a value of type `t` can contain a pointer of type `p` to tracked text. */
pragma[nomagic]
predicate canHoldPointer(Type t, PointerType p) {
  isTextPointer(p) and
  (holdsAny(t) or holdsPointer(t, p))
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
        holdsPrinter(call.getCalleeNode())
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
    (
      exists(Field f | f = c.asOneContent().(DataFlow::FieldContent).getField() |
        // Why: also the raw fields, which `String` can omit, but JSON and some formats print
        f.hasQualifiedName("net/url", "URL", _) and isTextField(f)
      )
      or
      // Why: `&url.URL{...}` keeps its fields behind the pointer
      isUrl(c.asOneContent().(DataFlow::PointerContent).getPointerType())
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
        // Why: each value with each field of the code is too many pairs for the time limit
        canHoldText(node.getType(), f)
      )
      or
      c.asOneContent() instanceof DataFlow::MapValueContent
      or
      // Why: there is one such content for each pointer type of all packages
      canHoldPointer(node.getType(), c.asOneContent().(DataFlow::PointerContent).getPointerType())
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
    predState = TText() and succState = TMasked() and writesPassword(pred, succ)
    or
    predState = TMasked() and succState = TMasked() and keepsUrlStart(pred, succ)
    or
    predState = TMasked() and succState = TText() and exposesUrl(pred, succ)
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
