package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/go-gl/gl/v3.3-core/gl"
	mathgl "github.com/go-gl/mathgl/mgl32"
)

type Shader struct {
	ID uint32
}

func NewShader(vertexPath string, fragmentPath string) (*Shader, error) {
	vertexCodeBytes, err := os.ReadFile(vertexPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read vertex shader: %v", err)
	}

	fragmentCodeBytes, err := os.ReadFile(fragmentPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read fragment shader: %v", err)
	}

	vertexCode := string(vertexCodeBytes[:])
	fragmentCode := string(fragmentCodeBytes[:])

	vertexShader, err := compileShader(gl.VERTEX_SHADER, vertexCode)
	if err != nil {
		return nil, err
	}

	fragmentShader, err := compileShader(gl.FRAGMENT_SHADER, fragmentCode)
	if err != nil {
		return nil, err
	}

	program := gl.CreateProgram()
	gl.AttachShader(program, vertexShader)
	gl.AttachShader(program, fragmentShader)

	gl.LinkProgram(program)

	var status int32
	gl.GetProgramiv(program, gl.LINK_STATUS, &status)
	if status == gl.FALSE {
		var logLength int32
		gl.GetProgramiv(program, gl.INFO_LOG_LENGTH, &logLength)
		log := strings.Repeat("\x00", int(logLength+1))
		gl.GetProgramInfoLog(program, logLength, nil, gl.Str(log))
		return nil, fmt.Errorf("failed to link program: %v", log)
	}

	gl.DeleteShader(vertexShader)
	gl.DeleteShader(fragmentShader)

	return &Shader{ID: program}, nil
}

func (s *Shader) Use() {
	gl.UseProgram(s.ID)
}

func (s *Shader) SetBool(name string, value bool) {
	var intValue int32
	if value {
		intValue = 1
	}
	s.SetInt(name, intValue)
}

func (s *Shader) SetInt(name string, value int32) {
	location := gl.GetUniformLocation(s.ID, gl.Str(name+"\x00"))
	gl.Uniform1i(location, value)
}

func (s *Shader) SetFloat(name string, value float32) {
	location := gl.GetUniformLocation(s.ID, gl.Str(name+"\x00"))
	gl.Uniform1f(location, value)
}

func (s *Shader) SetVec2(name string, value mathgl.Vec2) {
	gl.Uniform2fv(gl.GetUniformLocation(s.ID, gl.Str(name+"\x00")), 1, &value[0])
}

func (s *Shader) SetVec3(name string, value mathgl.Vec3) {
	gl.Uniform3fv(gl.GetUniformLocation(s.ID, gl.Str(name+"\x00")), 1, &value[0])
}

func (s *Shader) SetVec4(name string, value mathgl.Vec4) {
	gl.Uniform4fv(gl.GetUniformLocation(s.ID, gl.Str(name+"\x00")), 1, &value[0])
}

func (s *Shader) SetMat2(name string, mat mathgl.Mat2) {
	gl.UniformMatrix2fv(gl.GetUniformLocation(s.ID, gl.Str(name+"\x00")), 1, false, &mat[0])
}

func (s *Shader) SetMat3(name string, mat mathgl.Mat3) {
	gl.UniformMatrix3fv(gl.GetUniformLocation(s.ID, gl.Str(name+"\x00")), 1, false, &mat[0])
}

func (s *Shader) SetMat4(name string, mat mathgl.Mat4) {
	gl.UniformMatrix4fv(gl.GetUniformLocation(s.ID, gl.Str(name+"\x00")), 1, false, &mat[0])
}

// void setVec2(const std::string &name, const glm::vec2 &value) const
// {
// 	glUniform2fv(glGetUniformLocation(ID, name.c_str()), 1, &value[0]);
// }
// void setVec2(const std::string &name, float x, float y) const
// {
// 	glUniform2f(glGetUniformLocation(ID, name.c_str()), x, y);
// }
// // ------------------------------------------------------------------------
// void setVec3(const std::string &name, const glm::vec3 &value) const
// {
// 	glUniform3fv(glGetUniformLocation(ID, name.c_str()), 1, &value[0]);
// }
// void setVec3(const std::string &name, float x, float y, float z) const
// {
// 	glUniform3f(glGetUniformLocation(ID, name.c_str()), x, y, z);
// }
// // ------------------------------------------------------------------------
// void setVec4(const std::string &name, const glm::vec4 &value) const
// {
// 	glUniform4fv(glGetUniformLocation(ID, name.c_str()), 1, &value[0]);
// }
// void setVec4(const std::string &name, float x, float y, float z, float w)
// {
// 	glUniform4f(glGetUniformLocation(ID, name.c_str()), x, y, z, w);
// }
// // ------------------------------------------------------------------------
// void setMat2(const std::string &name, const glm::mat2 &mat) const
// {
// 	glUniformMatrix2fv(glGetUniformLocation(ID, name.c_str()), 1, GL_FALSE, &mat[0][0]);
// }
// // ------------------------------------------------------------------------
// void setMat3(const std::string &name, const glm::mat3 &mat) const
// {
// 	glUniformMatrix3fv(glGetUniformLocation(ID, name.c_str()), 1, GL_FALSE, &mat[0][0]);
// }
// // ------------------------------------------------------------------------
// void setMat4(const std::string &name, const glm::mat4 &mat) const
// {
// 	glUniformMatrix4fv(glGetUniformLocation(ID, name.c_str()), 1, GL_FALSE, &mat[0][0]);
// }

func compileShader(shaderType uint32, source string) (uint32, error) {
	shader := gl.CreateShader(shaderType)
	cSource, free := gl.Strs(source + "\x00")
	defer free()

	gl.ShaderSource(shader, 1, cSource, nil)
	gl.CompileShader(shader)

	var success int32
	gl.GetShaderiv(shader, gl.COMPILE_STATUS, &success)
	if success == gl.FALSE {
		var logLength int32
		gl.GetShaderiv(shader, gl.INFO_LOG_LENGTH, &logLength)

		log := make([]uint8, logLength)
		gl.GetShaderInfoLog(shader, logLength, nil, &log[0])
		return 0, fmt.Errorf("shader compile error: %s", gl.GoStr(&log[0]))
	}
	return shader, nil
}
