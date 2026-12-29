//go:build darwin

package objc

import (
	"errors"
	"strings"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego/objc"
)

func TestResolve(t *testing.T) {
	var cls Class
	var alloc, length SEL
	table := Table{
		Classes:   []ClassSlot{{Name: "NSString", Ptr: &cls}},
		Selectors: []SelectorSlot{{Name: "alloc", Ptr: &alloc}, {Name: "length", Ptr: &length}},
		Checks: []Check{
			{Class: &cls, Sel: &alloc, Static: true, Spell: "+[NSString alloc]"},
			{Class: &cls, Sel: &length, Spell: "-[NSString length]"},
		},
	}
	if err := table.Resolve("test", foundationPath); err != nil {
		t.Fatal(err)
	}
	if cls == 0 || alloc == 0 || length == 0 {
		t.Fatalf("not resolved: %v %v %v", cls, alloc, length)
	}
	if n := objc.Send[int](NSString("four"), length); n != 4 {
		t.Errorf("length = %d, want 4", n)
	}
}

func TestResolveNamesWhatIsMissing(t *testing.T) {
	var cls Class
	var sel SEL
	err := Table{Classes: []ClassSlot{{Name: "GoObjcNoSuchClass", Ptr: &cls}}}.Resolve("test", foundationPath)
	if err == nil || !strings.Contains(err.Error(), "GoObjcNoSuchClass") {
		t.Errorf("missing class: %v", err)
	}
	err = Table{
		Classes:   []ClassSlot{{Name: "NSString", Ptr: &cls}},
		Selectors: []SelectorSlot{{Name: "goObjcNoSuchMessage", Ptr: &sel}},
		Checks:    []Check{{Class: &cls, Sel: &sel, Spell: "-[NSString goObjcNoSuchMessage]"}},
	}.Resolve("test", foundationPath)
	if err == nil || !strings.Contains(err.Error(), "-[NSString goObjcNoSuchMessage]") {
		t.Errorf("missing message: %v", err)
	}
	if err := (Table{}).Resolve("test", "/no/such/framework"); err == nil {
		t.Error("a framework that does not exist gives no error")
	}
}

func TestStringsAndData(t *testing.T) {
	WithPool(func() {
		for _, s := range []string{"", "plain", "Grüße, 世界 🙂"} {
			if got := GoString(NSString(s)); got != s {
				t.Errorf("GoString(NSString(%q)) = %q", s, got)
			}
		}
		if got := GoString(0); got != "" {
			t.Errorf("GoString(nil) = %q", got)
		}
		for _, b := range [][]byte{nil, {1, 0, 2}} {
			if n := objc.Send[int](NSData(b), objc.RegisterName("length")); n != len(b) {
				t.Errorf("length of NSData(%v) = %d", b, n)
			}
		}
	})
}

func TestRegisterClass(t *testing.T) {
	answer := objc.RegisterName("goObjcAnswer")
	def := ClassDef{
		Name:      "GoObjcTestClass",
		Super:     objc.GetClass("NSObject"),
		Protocols: []string{"GoObjcTestProtocol"},
		Methods:   []objc.MethodDef{{Cmd: answer, Fn: func(ID, SEL) int { return 42 }}},
	}
	c, err := RegisterClass(def)
	if err != nil {
		t.Fatal(err)
	}
	o := ID(c).Send(objc.RegisterName("new"))
	defer Release(o)
	if n := objc.Send[int](o, answer); n != 42 {
		t.Errorf("answer = %d, want 42", n)
	}
	if ClassNameOf(o) != def.Name || ClassName(c) != def.Name {
		t.Errorf("names: %q, %q", ClassNameOf(o), ClassName(c))
	}
	if !RespondsTo(c, answer) || RespondsTo(objc.GetClass("NSObject"), answer) {
		t.Error("RespondsTo is wrong")
	}
	if !ConformsTo(c, LookupProtocol("GoObjcTestProtocol")) {
		t.Error("the class does not conform to its protocol")
	}
	if _, err := RegisterClass(def); !errors.Is(err, ErrClassExists) {
		t.Errorf("second registration: %v", err)
	}
	if _, err := RegisterClass(ClassDef{Name: "GoObjcNoSuper"}); err == nil {
		t.Error("a class without a superclass gives no error")
	}
}

func TestRequiredMethods(t *testing.T) {
	p := DeclareProtocol("GoObjcRequired",
		MethodDesc{Sel: "goObjcMust", Types: "v@:", Required: true},
		MethodDesc{Sel: "goObjcMay", Types: "v@:"})
	got := RequiredMethods(p)
	if len(got) != 1 || got[0] != objc.RegisterName("goObjcMust") {
		t.Errorf("RequiredMethods = %v", got)
	}
}

func TestAssociated(t *testing.T) {
	o := ID(objc.GetClass("NSObject")).Send(objc.RegisterName("new"))
	defer Release(o)
	const key = "github.com/timzifer/go-objc/test"
	WithPool(func() { SetAssociated(o, key, NSString("value"), AssociateRetain) })
	if got := GoString(Associated(o, key)); got != "value" {
		t.Errorf("Associated = %q", got)
	}
	SetAssociated(o, key, 0, AssociateRetain)
	if got := Associated(o, key); got != 0 {
		t.Errorf("after removing: %v", got)
	}
}

func TestCallBlock(t *testing.T) {
	var got uintptr
	b := objc.NewBlock(func(_ objc.Block, v uintptr) { got = v })
	defer b.Release()
	CallBlock(*(*unsafe.Pointer)(unsafe.Pointer(&b)), 7)
	if got != 7 {
		t.Errorf("the block got %d, want 7", got)
	}
	CallBlock(nil) // does nothing
}
