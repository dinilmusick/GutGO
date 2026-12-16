package gutgo

import "testing"

func TestGutGO(t *testing.T) {
	if !IsBlank("   ") || IsBlank("a") {
		t.Fatal("IsBlank mismatch")
	}
	if !IsEmail("dev@skipo.io") || IsEmail("bad") {
		t.Fatal("IsEmail mismatch")
	}
	if got := CamelCase("hello-world_test"); got != "helloWorldTest" {
		t.Fatalf("CamelCase=%s", got)
	}
	if got := NormalizeStoragePath("/a//b/./c/"); got != "a/b/c" {
		t.Fatalf("NormalizeStoragePath=%s", got)
	}
	if !IsURL("https://skipo.io/app") || IsURL("not-a-url") {
		t.Fatal("IsURL mismatch")
	}
	if _, ok := TryParseJSON(`{"k":1}`); !ok {
		t.Fatal("TryParseJSON failed")
	}
	if Clamp(15, 0, 10) != 10 {
		t.Fatal("Clamp failed")
	}
	if len(UniqueStrings([]string{"a", "b", "a"})) != 2 {
		t.Fatal("UniqueStrings failed")
	}
}
