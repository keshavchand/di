package di

import "testing"

func TestBinderInjector(t *testing.T) {
	a := A{1, 2, 3}
	b := B{}
	err1 := BindObject("a", a)
	if err1 != nil {
		t.Error(err1)
	}
	err2 := BindObject("b", b)
	if err2 != nil {
		t.Error(err2)
	}

	obj1, err3 := GetInjectedObject("a")
	if err3 != nil {
		t.Error(err3)
	}
	obj2, err4 := GetInjectedObject("b")
	if err4 != nil {
		t.Error(err4)
	}

	anew, ok := obj1.(A)
	if !ok {
		t.Errorf("Expected Value A got erro %v", anew)
	}

	bnew, ok := obj2.(B)
	if !ok {
		t.Errorf("Expected Value B got erro %v", bnew)
	}

	if anew.a != 1 {
		t.Errorf("Value A unable to fetch internal variable %v", anew.a)
	}
	if anew.b != 2 {
		t.Errorf("Value A unable to fetch internal variable %v", anew.b)
	}
	if anew.c != 3 {
		t.Errorf("Value A unable to fetch internal variable %v", anew.c)
	}
}

func TestObjectConfig(t *testing.T) {
	a := A{1, 2, 3}
	b := B{}
	err1 := BindObject("a", a)
	if err1 != nil {
		t.Error(err1)
	}
	err2 := BindObject("b", b)
	if err2 != nil {
		t.Error(err2)
	}

	c := C{}
	err := ConfigObject(&c)
	if err != nil {
		t.Error(err)
	}

	if c.A.a != 1 {
		t.Errorf("Value A unable to fetch internal variable %v", c.A.a)
	}
	if c.A.b != 2 {
		t.Errorf("Value A unable to fetch internal variable %v", c.A.b)
	}
	if c.A.c != 3 {
		t.Errorf("Value A unable to fetch internal variable %v", c.A.c)
	}
}

type A struct {
	a int
	b int
	c int
}
type B struct{}

type C struct {
	A A `inject:"a"`
	B B `inject:"b"`
}
