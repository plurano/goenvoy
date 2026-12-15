package navidrome_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

// embeddedCase sends a foreign error through the same public client as the other network failures.
func embeddedCase(name string, err error, check func(*testing.T, error)) networkCase {
	return networkCase{name: name, cause: func(*http.Request) error { return err }, check: check}
}

// label returns a text for k.
func label(k int) string {
	if k > 0 {
		return "set"
	}
	return "unset"
}

// causeFor returns context.Canceled when k is positive and nil otherwise.
func causeFor(k int) error {
	if k > 0 {
		return context.Canceled
	}
	return nil
}

// causesFor returns a slice containing context.Canceled when k is positive and nil otherwise.
func causesFor(k int) []error {
	if k > 0 {
		return []error{context.Canceled}
	}
	return nil
}

// fNone is embedded data without methods.
type fNone struct{}

// iNone is an interface without methods.
type iNone interface{}

// vNone embeds fNone by value and unwraps to context.Canceled.
type vNone struct{ fNone }

// Error names the embedded type.
func (e vNone) Error() string { return fmt.Sprintf("value %T", e.fNone) }

// Unwrap returns context.Canceled.
func (vNone) Unwrap() error { return context.Canceled }

// pNone embeds *fNone by pointer and unwraps to context.Canceled.
type pNone struct{ *fNone }

// Error returns a fixed text.
func (pNone) Error() string { return "pointer None" }

// Unwrap returns context.Canceled.
func (pNone) Unwrap() error { return context.Canceled }

// wNone embeds iNone by interface and unwraps to context.Canceled.
type wNone struct{ iNone }

// Error returns a fixed text.
func (wNone) Error() string { return "interface None" }

// Unwrap returns context.Canceled.
func (wNone) Unwrap() error { return context.Canceled }

// fError is embedded data whose method reads it, so it panics on a nil receiver.
type fError struct{ k int }

// Error reads the data.
func (f *fError) Error() string { return label(f.k) }

// iError holds the method of fError.
type iError interface{ Error() string }

// vError embeds fError by value and unwraps to context.Canceled.
type vError struct{ fError }

// Error names the embedded type.
func (e vError) Error() string { return fmt.Sprintf("value %T", e.fError) }

// Unwrap returns context.Canceled.
func (vError) Unwrap() error { return context.Canceled }

// pError embeds *fError by pointer and unwraps to context.Canceled.
type pError struct{ *fError }

// Error returns a fixed text.
func (pError) Error() string { return "pointer Error" }

// Unwrap returns context.Canceled.
func (pError) Unwrap() error { return context.Canceled }

// wError embeds iError by interface and unwraps to context.Canceled.
type wError struct{ iError }

// Error returns a fixed text.
func (wError) Error() string { return "interface Error" }

// Unwrap returns context.Canceled.
func (wError) Unwrap() error { return context.Canceled }

// fUnwrap is embedded data whose method reads it, so it panics on a nil receiver.
type fUnwrap struct{ k int }

// Unwrap reads the data.
func (f *fUnwrap) Unwrap() error { return causeFor(f.k) }

// iUnwrap holds the method of fUnwrap.
type iUnwrap interface{ Unwrap() error }

// vUnwrap embeds fUnwrap by value and unwraps to context.Canceled.
type vUnwrap struct{ fUnwrap }

// Error names the embedded type.
func (e vUnwrap) Error() string { return fmt.Sprintf("value %T", e.fUnwrap) }

// Unwrap returns context.Canceled.
func (vUnwrap) Unwrap() error { return context.Canceled }

// pUnwrap embeds *fUnwrap by pointer and unwraps to context.Canceled.
type pUnwrap struct{ *fUnwrap }

// Error returns a fixed text.
func (pUnwrap) Error() string { return "pointer Unwrap" }

// Unwrap returns context.Canceled.
func (pUnwrap) Unwrap() error { return context.Canceled }

// wUnwrap embeds iUnwrap by interface and unwraps to context.Canceled.
type wUnwrap struct{ iUnwrap }

// Error returns a fixed text.
func (wUnwrap) Error() string { return "interface Unwrap" }

// Unwrap returns context.Canceled.
func (wUnwrap) Unwrap() error { return context.Canceled }

// fUnwrapList is embedded data whose method reads it, so it panics on a nil receiver.
type fUnwrapList struct{ k int }

// Unwrap reads the data.
func (f *fUnwrapList) Unwrap() []error { return causesFor(f.k) }

// iUnwrapList holds the method of fUnwrapList.
type iUnwrapList interface{ Unwrap() []error }

// vUnwrapList embeds fUnwrapList by value and unwraps to context.Canceled.
type vUnwrapList struct{ fUnwrapList }

// Error names the embedded type.
func (e vUnwrapList) Error() string { return fmt.Sprintf("value %T", e.fUnwrapList) }

// Unwrap returns context.Canceled.
func (vUnwrapList) Unwrap() error { return context.Canceled }

// pUnwrapList embeds *fUnwrapList by pointer and unwraps to context.Canceled.
type pUnwrapList struct{ *fUnwrapList }

// Error returns a fixed text.
func (pUnwrapList) Error() string { return "pointer UnwrapList" }

// Unwrap returns context.Canceled.
func (pUnwrapList) Unwrap() error { return context.Canceled }

// wUnwrapList embeds iUnwrapList by interface and unwraps to context.Canceled.
type wUnwrapList struct{ iUnwrapList }

// Error returns a fixed text.
func (wUnwrapList) Error() string { return "interface UnwrapList" }

// Unwrap returns context.Canceled.
func (wUnwrapList) Unwrap() error { return context.Canceled }

// fTimeout is embedded data whose method reads it, so it panics on a nil receiver.
type fTimeout struct{ k int }

// Timeout reads the data.
func (f *fTimeout) Timeout() bool { return f.k > 0 }

// iTimeout holds the method of fTimeout.
type iTimeout interface{ Timeout() bool }

// vTimeout embeds fTimeout by value and unwraps to context.Canceled.
type vTimeout struct{ fTimeout }

// Error names the embedded type.
func (e vTimeout) Error() string { return fmt.Sprintf("value %T", e.fTimeout) }

// Unwrap returns context.Canceled.
func (vTimeout) Unwrap() error { return context.Canceled }

// pTimeout embeds *fTimeout by pointer and unwraps to context.Canceled.
type pTimeout struct{ *fTimeout }

// Error returns a fixed text.
func (pTimeout) Error() string { return "pointer Timeout" }

// Unwrap returns context.Canceled.
func (pTimeout) Unwrap() error { return context.Canceled }

// wTimeout embeds iTimeout by interface and unwraps to context.Canceled.
type wTimeout struct{ iTimeout }

// Error returns a fixed text.
func (wTimeout) Error() string { return "interface Timeout" }

// Unwrap returns context.Canceled.
func (wTimeout) Unwrap() error { return context.Canceled }

// fTemporary is embedded data whose method reads it, so it panics on a nil receiver.
type fTemporary struct{ k int }

// Temporary reads the data.
func (f *fTemporary) Temporary() bool { return f.k > 0 }

// iTemporary holds the method of fTemporary.
type iTemporary interface{ Temporary() bool }

// vTemporary embeds fTemporary by value and unwraps to context.Canceled.
type vTemporary struct{ fTemporary }

// Error names the embedded type.
func (e vTemporary) Error() string { return fmt.Sprintf("value %T", e.fTemporary) }

// Unwrap returns context.Canceled.
func (vTemporary) Unwrap() error { return context.Canceled }

// pTemporary embeds *fTemporary by pointer and unwraps to context.Canceled.
type pTemporary struct{ *fTemporary }

// Error returns a fixed text.
func (pTemporary) Error() string { return "pointer Temporary" }

// Unwrap returns context.Canceled.
func (pTemporary) Unwrap() error { return context.Canceled }

// wTemporary embeds iTemporary by interface and unwraps to context.Canceled.
type wTemporary struct{ iTemporary }

// Error returns a fixed text.
func (wTemporary) Error() string { return "interface Temporary" }

// Unwrap returns context.Canceled.
func (wTemporary) Unwrap() error { return context.Canceled }

// fIs is embedded data whose method reads it, so it panics on a nil receiver.
type fIs struct{ k int }

// Is reads the data.
func (f *fIs) Is(error) bool { return f.k > 0 }

// iIs holds the method of fIs.
type iIs interface{ Is(error) bool }

// vIs embeds fIs by value and unwraps to context.Canceled.
type vIs struct{ fIs }

// Error names the embedded type.
func (e vIs) Error() string { return fmt.Sprintf("value %T", e.fIs) }

// Unwrap returns context.Canceled.
func (vIs) Unwrap() error { return context.Canceled }

// pIs embeds *fIs by pointer and unwraps to context.Canceled.
type pIs struct{ *fIs }

// Error returns a fixed text.
func (pIs) Error() string { return "pointer Is" }

// Unwrap returns context.Canceled.
func (pIs) Unwrap() error { return context.Canceled }

// wIs embeds iIs by interface and unwraps to context.Canceled.
type wIs struct{ iIs }

// Error returns a fixed text.
func (wIs) Error() string { return "interface Is" }

// Unwrap returns context.Canceled.
func (wIs) Unwrap() error { return context.Canceled }

// fAs is embedded data whose method reads it, so it panics on a nil receiver.
type fAs struct{ k int }

// As reads the data.
func (f *fAs) As(any) bool { return f.k > 0 }

// iAs holds the method of fAs.
type iAs interface{ As(any) bool }

// vAs embeds fAs by value and unwraps to context.Canceled.
type vAs struct{ fAs }

// Error names the embedded type.
func (e vAs) Error() string { return fmt.Sprintf("value %T", e.fAs) }

// Unwrap returns context.Canceled.
func (vAs) Unwrap() error { return context.Canceled }

// pAs embeds *fAs by pointer and unwraps to context.Canceled.
type pAs struct{ *fAs }

// Error returns a fixed text.
func (pAs) Error() string { return "pointer As" }

// Unwrap returns context.Canceled.
func (pAs) Unwrap() error { return context.Canceled }

// wAs embeds iAs by interface and unwraps to context.Canceled.
type wAs struct{ iAs }

// Error returns a fixed text.
func (wAs) Error() string { return "interface As" }

// Unwrap returns context.Canceled.
func (wAs) Unwrap() error { return context.Canceled }

// fErrorInt is embedded data whose method reads it, so it panics on a nil receiver.
type fErrorInt struct{ k int }

// Error reads the data.
func (f *fErrorInt) Error(int) string { return label(f.k) }

// iErrorInt holds the method of fErrorInt.
type iErrorInt interface{ Error(int) string }

// vErrorInt embeds fErrorInt by value and unwraps to context.Canceled.
type vErrorInt struct{ fErrorInt }

// Error names the embedded type.
func (e vErrorInt) Error() string { return fmt.Sprintf("value %T", e.fErrorInt) }

// Unwrap returns context.Canceled.
func (vErrorInt) Unwrap() error { return context.Canceled }

// pErrorInt embeds *fErrorInt by pointer and unwraps to context.Canceled.
type pErrorInt struct{ *fErrorInt }

// Error returns a fixed text.
func (pErrorInt) Error() string { return "pointer ErrorInt" }

// Unwrap returns context.Canceled.
func (pErrorInt) Unwrap() error { return context.Canceled }

// wErrorInt embeds iErrorInt by interface and unwraps to context.Canceled.
type wErrorInt struct{ iErrorInt }

// Error returns a fixed text.
func (wErrorInt) Error() string { return "interface ErrorInt" }

// Unwrap returns context.Canceled.
func (wErrorInt) Unwrap() error { return context.Canceled }

// fUnwrapInt is embedded data whose method reads it, so it panics on a nil receiver.
type fUnwrapInt struct{ k int }

// Unwrap reads the data.
func (f *fUnwrapInt) Unwrap(int) error { return causeFor(f.k) }

// iUnwrapInt holds the method of fUnwrapInt.
type iUnwrapInt interface{ Unwrap(int) error }

// vUnwrapInt embeds fUnwrapInt by value and unwraps to context.Canceled.
type vUnwrapInt struct{ fUnwrapInt }

// Error names the embedded type.
func (e vUnwrapInt) Error() string { return fmt.Sprintf("value %T", e.fUnwrapInt) }

// Unwrap returns context.Canceled.
func (vUnwrapInt) Unwrap() error { return context.Canceled }

// pUnwrapInt embeds *fUnwrapInt by pointer and unwraps to context.Canceled.
type pUnwrapInt struct{ *fUnwrapInt }

// Error returns a fixed text.
func (pUnwrapInt) Error() string { return "pointer UnwrapInt" }

// Unwrap returns context.Canceled.
func (pUnwrapInt) Unwrap() error { return context.Canceled }

// wUnwrapInt embeds iUnwrapInt by interface and unwraps to context.Canceled.
type wUnwrapInt struct{ iUnwrapInt }

// Error returns a fixed text.
func (wUnwrapInt) Error() string { return "interface UnwrapInt" }

// Unwrap returns context.Canceled.
func (wUnwrapInt) Unwrap() error { return context.Canceled }

// fUnwrapListInt is embedded data whose method reads it, so it panics on a nil receiver.
type fUnwrapListInt struct{ k int }

// Unwrap reads the data.
func (f *fUnwrapListInt) Unwrap(int) []error { return causesFor(f.k) }

// iUnwrapListInt holds the method of fUnwrapListInt.
type iUnwrapListInt interface{ Unwrap(int) []error }

// vUnwrapListInt embeds fUnwrapListInt by value and unwraps to context.Canceled.
type vUnwrapListInt struct{ fUnwrapListInt }

// Error names the embedded type.
func (e vUnwrapListInt) Error() string { return fmt.Sprintf("value %T", e.fUnwrapListInt) }

// Unwrap returns context.Canceled.
func (vUnwrapListInt) Unwrap() error { return context.Canceled }

// pUnwrapListInt embeds *fUnwrapListInt by pointer and unwraps to context.Canceled.
type pUnwrapListInt struct{ *fUnwrapListInt }

// Error returns a fixed text.
func (pUnwrapListInt) Error() string { return "pointer UnwrapListInt" }

// Unwrap returns context.Canceled.
func (pUnwrapListInt) Unwrap() error { return context.Canceled }

// wUnwrapListInt embeds iUnwrapListInt by interface and unwraps to context.Canceled.
type wUnwrapListInt struct{ iUnwrapListInt }

// Error returns a fixed text.
func (wUnwrapListInt) Error() string { return "interface UnwrapListInt" }

// Unwrap returns context.Canceled.
func (wUnwrapListInt) Unwrap() error { return context.Canceled }

// fTimeoutInt is embedded data whose method reads it, so it panics on a nil receiver.
type fTimeoutInt struct{ k int }

// Timeout reads the data.
func (f *fTimeoutInt) Timeout(int) bool { return f.k > 0 }

// iTimeoutInt holds the method of fTimeoutInt.
type iTimeoutInt interface{ Timeout(int) bool }

// vTimeoutInt embeds fTimeoutInt by value and unwraps to context.Canceled.
type vTimeoutInt struct{ fTimeoutInt }

// Error names the embedded type.
func (e vTimeoutInt) Error() string { return fmt.Sprintf("value %T", e.fTimeoutInt) }

// Unwrap returns context.Canceled.
func (vTimeoutInt) Unwrap() error { return context.Canceled }

// pTimeoutInt embeds *fTimeoutInt by pointer and unwraps to context.Canceled.
type pTimeoutInt struct{ *fTimeoutInt }

// Error returns a fixed text.
func (pTimeoutInt) Error() string { return "pointer TimeoutInt" }

// Unwrap returns context.Canceled.
func (pTimeoutInt) Unwrap() error { return context.Canceled }

// wTimeoutInt embeds iTimeoutInt by interface and unwraps to context.Canceled.
type wTimeoutInt struct{ iTimeoutInt }

// Error returns a fixed text.
func (wTimeoutInt) Error() string { return "interface TimeoutInt" }

// Unwrap returns context.Canceled.
func (wTimeoutInt) Unwrap() error { return context.Canceled }

// fTemporaryInt is embedded data whose method reads it, so it panics on a nil receiver.
type fTemporaryInt struct{ k int }

// Temporary reads the data.
func (f *fTemporaryInt) Temporary(int) bool { return f.k > 0 }

// iTemporaryInt holds the method of fTemporaryInt.
type iTemporaryInt interface{ Temporary(int) bool }

// vTemporaryInt embeds fTemporaryInt by value and unwraps to context.Canceled.
type vTemporaryInt struct{ fTemporaryInt }

// Error names the embedded type.
func (e vTemporaryInt) Error() string { return fmt.Sprintf("value %T", e.fTemporaryInt) }

// Unwrap returns context.Canceled.
func (vTemporaryInt) Unwrap() error { return context.Canceled }

// pTemporaryInt embeds *fTemporaryInt by pointer and unwraps to context.Canceled.
type pTemporaryInt struct{ *fTemporaryInt }

// Error returns a fixed text.
func (pTemporaryInt) Error() string { return "pointer TemporaryInt" }

// Unwrap returns context.Canceled.
func (pTemporaryInt) Unwrap() error { return context.Canceled }

// wTemporaryInt embeds iTemporaryInt by interface and unwraps to context.Canceled.
type wTemporaryInt struct{ iTemporaryInt }

// Error returns a fixed text.
func (wTemporaryInt) Error() string { return "interface TemporaryInt" }

// Unwrap returns context.Canceled.
func (wTemporaryInt) Unwrap() error { return context.Canceled }

// fIsString is embedded data whose method reads it, so it panics on a nil receiver.
type fIsString struct{ k int }

// Is reads the data.
func (f *fIsString) Is(string) bool { return f.k > 0 }

// iIsString holds the method of fIsString.
type iIsString interface{ Is(string) bool }

// vIsString embeds fIsString by value and unwraps to context.Canceled.
type vIsString struct{ fIsString }

// Error names the embedded type.
func (e vIsString) Error() string { return fmt.Sprintf("value %T", e.fIsString) }

// Unwrap returns context.Canceled.
func (vIsString) Unwrap() error { return context.Canceled }

// pIsString embeds *fIsString by pointer and unwraps to context.Canceled.
type pIsString struct{ *fIsString }

// Error returns a fixed text.
func (pIsString) Error() string { return "pointer IsString" }

// Unwrap returns context.Canceled.
func (pIsString) Unwrap() error { return context.Canceled }

// wIsString embeds iIsString by interface and unwraps to context.Canceled.
type wIsString struct{ iIsString }

// Error returns a fixed text.
func (wIsString) Error() string { return "interface IsString" }

// Unwrap returns context.Canceled.
func (wIsString) Unwrap() error { return context.Canceled }

// fAsString is embedded data whose method reads it, so it panics on a nil receiver.
type fAsString struct{ k int }

// As reads the data.
func (f *fAsString) As(string) bool { return f.k > 0 }

// iAsString holds the method of fAsString.
type iAsString interface{ As(string) bool }

// vAsString embeds fAsString by value and unwraps to context.Canceled.
type vAsString struct{ fAsString }

// Error names the embedded type.
func (e vAsString) Error() string { return fmt.Sprintf("value %T", e.fAsString) }

// Unwrap returns context.Canceled.
func (vAsString) Unwrap() error { return context.Canceled }

// pAsString embeds *fAsString by pointer and unwraps to context.Canceled.
type pAsString struct{ *fAsString }

// Error returns a fixed text.
func (pAsString) Error() string { return "pointer AsString" }

// Unwrap returns context.Canceled.
func (pAsString) Unwrap() error { return context.Canceled }

// wAsString embeds iAsString by interface and unwraps to context.Canceled.
type wAsString struct{ iAsString }

// Error returns a fixed text.
func (wAsString) Error() string { return "interface AsString" }

// Unwrap returns context.Canceled.
func (wAsString) Unwrap() error { return context.Canceled }

// valueCases returns errors embedding a field by value.
func valueCases() []networkCase {
	return []networkCase{
		embeddedCase("value None set", &vNone{}, wantCanceled),
		embeddedCase("value Error set", &vError{}, wantCanceled),
		embeddedCase("value Unwrap set", &vUnwrap{}, wantCanceled),
		embeddedCase("value UnwrapList set", &vUnwrapList{}, wantCanceled),
		embeddedCase("value Timeout set", &vTimeout{}, wantCanceled),
		embeddedCase("value Temporary set", &vTemporary{}, wantCanceled),
		embeddedCase("value Is set", &vIs{}, wantCanceled),
		embeddedCase("value As set", &vAs{}, wantCanceled),
		embeddedCase("value ErrorInt set", &vErrorInt{}, wantCanceled),
		embeddedCase("value UnwrapInt set", &vUnwrapInt{}, wantCanceled),
		embeddedCase("value UnwrapListInt set", &vUnwrapListInt{}, wantCanceled),
		embeddedCase("value TimeoutInt set", &vTimeoutInt{}, wantCanceled),
		embeddedCase("value TemporaryInt set", &vTemporaryInt{}, wantCanceled),
		embeddedCase("value IsString set", &vIsString{}, wantCanceled),
		embeddedCase("value AsString set", &vAsString{}, wantCanceled),
	}
}

// pointerCases returns errors embedding a field by pointer.
func pointerCases() []networkCase {
	return []networkCase{
		embeddedCase("pointer None set", &pNone{&fNone{}}, wantCanceled),
		embeddedCase("pointer None nil", &pNone{}, wantCanceled),
		embeddedCase("pointer Error set", &pError{&fError{}}, wantCanceled),
		embeddedCase("pointer Error nil", &pError{}, wantCanceled),
		embeddedCase("pointer Unwrap set", &pUnwrap{&fUnwrap{}}, wantCanceled),
		embeddedCase("pointer Unwrap nil", &pUnwrap{}, wantCanceled),
		embeddedCase("pointer UnwrapList set", &pUnwrapList{&fUnwrapList{}}, wantCanceled),
		embeddedCase("pointer UnwrapList nil", &pUnwrapList{}, wantCanceled),
		embeddedCase("pointer Timeout set", &pTimeout{&fTimeout{}}, wantCanceled),
		embeddedCase("pointer Timeout nil", &pTimeout{}, wantFailure),
		embeddedCase("pointer Temporary set", &pTemporary{&fTemporary{}}, wantCanceled),
		embeddedCase("pointer Temporary nil", &pTemporary{}, wantFailure),
		embeddedCase("pointer Is set", &pIs{&fIs{}}, wantCanceled),
		embeddedCase("pointer Is nil", &pIs{}, wantFailure),
		embeddedCase("pointer As set", &pAs{&fAs{}}, wantCanceled),
		embeddedCase("pointer As nil", &pAs{}, wantFailure),
		embeddedCase("pointer ErrorInt set", &pErrorInt{&fErrorInt{}}, wantCanceled),
		embeddedCase("pointer ErrorInt nil", &pErrorInt{}, wantCanceled),
		embeddedCase("pointer UnwrapInt set", &pUnwrapInt{&fUnwrapInt{}}, wantCanceled),
		embeddedCase("pointer UnwrapInt nil", &pUnwrapInt{}, wantCanceled),
		embeddedCase("pointer UnwrapListInt set", &pUnwrapListInt{&fUnwrapListInt{}}, wantCanceled),
		embeddedCase("pointer UnwrapListInt nil", &pUnwrapListInt{}, wantCanceled),
		embeddedCase("pointer TimeoutInt set", &pTimeoutInt{&fTimeoutInt{}}, wantCanceled),
		embeddedCase("pointer TimeoutInt nil", &pTimeoutInt{}, wantCanceled),
		embeddedCase("pointer TemporaryInt set", &pTemporaryInt{&fTemporaryInt{}}, wantCanceled),
		embeddedCase("pointer TemporaryInt nil", &pTemporaryInt{}, wantCanceled),
		embeddedCase("pointer IsString set", &pIsString{&fIsString{}}, wantCanceled),
		embeddedCase("pointer IsString nil", &pIsString{}, wantCanceled),
		embeddedCase("pointer AsString set", &pAsString{&fAsString{}}, wantCanceled),
		embeddedCase("pointer AsString nil", &pAsString{}, wantCanceled),
	}
}

// interfaceCases returns errors embedding a field by interface.
func interfaceCases() []networkCase {
	return []networkCase{
		embeddedCase("interface None set", &wNone{&fNone{}}, wantCanceled),
		embeddedCase("interface None nil", &wNone{}, wantCanceled),
		embeddedCase("interface Error set", &wError{&fError{}}, wantCanceled),
		embeddedCase("interface Error nil", &wError{}, wantCanceled),
		embeddedCase("interface Unwrap set", &wUnwrap{&fUnwrap{}}, wantCanceled),
		embeddedCase("interface Unwrap nil", &wUnwrap{}, wantCanceled),
		embeddedCase("interface UnwrapList set", &wUnwrapList{&fUnwrapList{}}, wantCanceled),
		embeddedCase("interface UnwrapList nil", &wUnwrapList{}, wantCanceled),
		embeddedCase("interface Timeout set", &wTimeout{&fTimeout{}}, wantCanceled),
		embeddedCase("interface Timeout nil", &wTimeout{}, wantFailure),
		embeddedCase("interface Temporary set", &wTemporary{&fTemporary{}}, wantCanceled),
		embeddedCase("interface Temporary nil", &wTemporary{}, wantFailure),
		embeddedCase("interface Is set", &wIs{&fIs{}}, wantCanceled),
		embeddedCase("interface Is nil", &wIs{}, wantFailure),
		embeddedCase("interface As set", &wAs{&fAs{}}, wantCanceled),
		embeddedCase("interface As nil", &wAs{}, wantFailure),
		embeddedCase("interface ErrorInt set", &wErrorInt{&fErrorInt{}}, wantCanceled),
		embeddedCase("interface ErrorInt nil", &wErrorInt{}, wantCanceled),
		embeddedCase("interface UnwrapInt set", &wUnwrapInt{&fUnwrapInt{}}, wantCanceled),
		embeddedCase("interface UnwrapInt nil", &wUnwrapInt{}, wantCanceled),
		embeddedCase("interface UnwrapListInt set", &wUnwrapListInt{&fUnwrapListInt{}}, wantCanceled),
		embeddedCase("interface UnwrapListInt nil", &wUnwrapListInt{}, wantCanceled),
		embeddedCase("interface TimeoutInt set", &wTimeoutInt{&fTimeoutInt{}}, wantCanceled),
		embeddedCase("interface TimeoutInt nil", &wTimeoutInt{}, wantCanceled),
		embeddedCase("interface TemporaryInt set", &wTemporaryInt{&fTemporaryInt{}}, wantCanceled),
		embeddedCase("interface TemporaryInt nil", &wTemporaryInt{}, wantCanceled),
		embeddedCase("interface IsString set", &wIsString{&fIsString{}}, wantCanceled),
		embeddedCase("interface IsString nil", &wIsString{}, wantCanceled),
		embeddedCase("interface AsString set", &wAsString{&fAsString{}}, wantCanceled),
		embeddedCase("interface AsString nil", &wAsString{}, wantCanceled),
	}
}
