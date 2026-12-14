package nebula

import "github.com/egoist/mygo/ui/shader"

// shaderOptions wraps uniforms in the options a shader draws with.
func shaderOptions(uniforms map[string]any) shader.Options {
	return shader.Options{Uniforms: uniforms}
}
