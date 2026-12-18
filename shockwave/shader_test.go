package shockwave

import "testing"

// The package variable compiles the shader with MustCompile; reaching this
// test proves the shader source is valid MyGo shader language.
func TestShaderCompiles(t *testing.T) {
	if shockwaveShader == nil {
		t.Fatal("shader did not compile")
	}
}
