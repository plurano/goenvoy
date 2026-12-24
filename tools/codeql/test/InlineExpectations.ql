/**
 * Compares the `$ Alert` marks of a fixture with the results. The same query in codeql/go-all
 * (utils/test/InlineExpectationsTestQuery.ql, MIT) does not compile from a downloaded pack.
 *
 * @kind test-postprocess
 */

private import go
private import codeql.util.test.InlineExpectationsTest as T
private import utils.test.internal.InlineExpectationsTestImpl
import T::TestPostProcessing
import T::TestPostProcessing::Make<Impl>
