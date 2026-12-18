package metal

import "testing"

// The package variables compile both shaders with MustCompile; reaching this
// test proves the shader source is valid MyGo shader language.
func TestShadersCompile(t *testing.T) {
	if metalShader == nil || fallbackShader == nil {
		t.Fatal("shaders did not compile")
	}
}
