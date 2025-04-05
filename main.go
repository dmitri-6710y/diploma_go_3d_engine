package main

import (
	"fmt"
	"math"
	"runtime"
	"unsafe"

	gl "github.com/go-gl/gl/v2.1/gl"
	glfw "github.com/go-gl/glfw/v3.3/glfw"
)

const vertexShaderSource string = `
	#version 330 core
	layout (location = 0) in vec3 aPos;

	out vec4 vertexColor;

	void main()
	{
		gl_Position = vec4(aPos.x, aPos.y, aPos.z, 1.0);
		vertexColor = vec4(0.5, 0.0, 0.0, 1.0);
	}
`

const fragmentShaderSource = `
	#version 330 core
	out vec4 FragColor;

	uniform vec4 ourColor;

	void main()
	{
		FragColor = ourColor;
	}
`

var success int32
var cInfoLog uint8
var infoLog string

func init() {
	// See documentation for functions that are only allowed to be called from the main thread.
	runtime.LockOSThread()
}
func main() {
	err := glfw.Init()
	if err != nil {
		panic(err)
	}

	glfw.WindowHint(glfw.Hint(glfw.ContextVersionMajor), 3)
	glfw.WindowHint(glfw.Hint(glfw.ContextVersionMinor), 3)
	glfw.WindowHint(glfw.Hint(glfw.OpenGLProfile), glfw.OpenGLCoreProfile)

	window, err := glfw.CreateWindow(
		800, 600, "raylib [core] example - basic window", nil, nil,
	)
	if err != nil {
		panic(err)
	}

	defer glfw.Terminate()

	window.MakeContextCurrent()

	gl.Init()
	gl.Viewport(0, 0, 800, 600)

	window.SetFramebufferSizeCallback(framebuffer_size_callback)

	// SHADERS SETUP
	// -------------

	vertexShader, err := compileShader(gl.VERTEX_SHADER, vertexShaderSource)
	if err != nil {
		panic(err)
	}

	fragmentShader, err := compileShader(
		gl.FRAGMENT_SHADER, fragmentShaderSource,
	)
	if err != nil {
		panic(err)
	}

	// fragmentShaderOrange, err := compileShader(gl.FRAGMENT_SHADER, fragmentShader1Source)
	// if err != nil {
	// 	panic(err)
	// }
	// fragmentShaderYellow, err := compileShader(gl.FRAGMENT_SHADER, fragmentShader2Source)
	// if err != nil {
	// 	panic(err)
	// }

	// shaderProgramOrange := gl.CreateProgram()
	// shaderProgramYellow := gl.CreateProgram()
	shaderProgram := gl.CreateProgram()

	// gl.AttachShader(shaderProgramOrange, vertexShader)
	// gl.AttachShader(shaderProgramOrange, fragmentShaderOrange)
	// gl.AttachShader(shaderProgramYellow, vertexShader)
	// gl.AttachShader(shaderProgramYellow, fragmentShaderYellow)
	// gl.LinkProgram(shaderProgramOrange)
	// gl.LinkProgram(shaderProgramYellow)
	gl.AttachShader(shaderProgram, vertexShader)
	gl.AttachShader(shaderProgram, fragmentShader)
	gl.LinkProgram(shaderProgram)

	// gl.GetProgramiv(shaderProgramOrange, gl.LINK_STATUS, &success)
	// if success == gl.FALSE {
	// 	gl.GetProgramInfoLog(shaderProgramOrange, 512, nil, &cInfoLog)
	// 	infoLog = gl.GoStr(&cInfoLog)
	// 	panic(infoLog)
	// }

	// gl.GetProgramiv(shaderProgramYellow, gl.LINK_STATUS, &success)
	// if success == gl.FALSE {
	// 	gl.GetProgramInfoLog(shaderProgramYellow, 512, nil, &cInfoLog)
	// 	infoLog = gl.GoStr(&cInfoLog)
	// 	panic(infoLog)
	// }

	gl.GetProgramiv(shaderProgram, gl.LINK_STATUS, &success)
	if success == gl.FALSE {
		gl.GetProgramInfoLog(shaderProgram, 512, nil, &cInfoLog)
		infoLog = gl.GoStr(&cInfoLog)
		panic(infoLog)
	}

	// gl.DeleteShader(vertexShader)
	// gl.DeleteShader(fragmentShaderOrange)

	// VERTEX SETUP
	// ------------

	// var vertices []float32 = []float32{
	// 	0.5, 0.5, 0.0, // top right
	// 	0.5, -0.5, 0.0, // bottom right
	// 	-0.5, -0.5, 0.0, // bottom left
	// 	-0.5, 0.5, 0.0, // top left
	// }
	// var indices []uint32 = []uint32{ // note that we start from 0!
	// 	0, 1, 3, // first triangle
	// 	1, 2, 3, // second triangle
	// }

	// firstTriangle := []float32{
	// 	-0.9, -0.5, 0.0, // left
	// 	-0.0, -0.5, 0.0, // right
	// 	-0.45, 0.5, 0.0, // top
	// }
	// secondTriangle := []float32{
	// 	0.0, -0.5, 0.0, // left
	// 	0.9, -0.5, 0.0, // right
	// 	0.45, 0.5, 0.0, // top
	// }
	triangle := []float32{
		0.0, 0.5, 0.0, // top
		0.5, -0.5, 0.0, // right
		-0.5, -0.5, 0.0, // left
	}
	//var VBO, VAO, EBO uint32
	// VBOs := make([]uint32, 2)
	// VAOs := make([]uint32, 2)

	var VBO, VAO uint32

	// gl.GenVertexArrays(1, &VAO)
	// gl.GenBuffers(1, &VBO)
	// gl.GenBuffers(1, &EBO)

	gl.GenVertexArrays(1, &VAO)
	gl.GenBuffers(1, &VBO)

	// gl.BindVertexArray(VAO)

	// gl.BindBuffer(gl.ARRAY_BUFFER, VBO)
	// gl.BufferData(gl.ARRAY_BUFFER, len(vertices)*4, unsafe.Pointer(&vertices[0]), gl.STATIC_DRAW) // 4 bytes per float32

	// gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, EBO)
	// gl.BufferData(gl.ELEMENT_ARRAY_BUFFER, len(indices)*4, unsafe.Pointer(&indices[0]), gl.STATIC_DRAW)

	// gl.VertexAttribPointer(0, 3, gl.FLOAT, false, 3*4, gl.PtrOffset(0)) // Stride 3*4 bytes
	// gl.EnableVertexAttribArray(0)

	// // Unbind VBO and VAO
	// gl.BindBuffer(gl.ARRAY_BUFFER, 0)
	// gl.BindVertexArray(0)

	// // first
	// // -----
	// gl.BindVertexArray(VAOs[0])
	// gl.BindBuffer(gl.ARRAY_BUFFER, VBOs[0])
	// gl.BufferData(gl.ARRAY_BUFFER, len(firstTriangle)*4, unsafe.Pointer(&firstTriangle[0]), gl.STATIC_DRAW)
	// gl.VertexAttribPointer(0, 3, gl.FLOAT, false, 3*4, gl.PtrOffset(0)) // Stride 3*4 bytes
	// gl.EnableVertexAttribArray(0)
	// // second
	// // -----
	// gl.BindVertexArray(VAOs[1])
	// gl.BindBuffer(gl.ARRAY_BUFFER, VBOs[1])
	// gl.BufferData(gl.ARRAY_BUFFER, len(firstTriangle)*4, unsafe.Pointer(&secondTriangle[0]), gl.STATIC_DRAW)
	// gl.VertexAttribPointer(0, 3, gl.FLOAT, false, 3*4, gl.PtrOffset(0)) // Stride 3*4 bytes
	// gl.EnableVertexAttribArray(0)

	// gl.BindVertexArray(VAOs)
	// gl.BindBuffer(gl.ARRAY_BUFFER, VBOs[1])
	// gl.BufferData(gl.ARRAY_BUFFER, len(firstTriangle)*4, unsafe.Pointer(&secondTriangle[0]), gl.STATIC_DRAW)
	// gl.VertexAttribPointer(0, 3, gl.FLOAT, false, 3*4, gl.PtrOffset(0)) // Stride 3*4 bytes
	// gl.EnableVertexAttribArray(0)

	gl.BindVertexArray(VAO)
	gl.BindBuffer(gl.ARRAY_BUFFER, VBO)
	gl.BufferData(
		gl.ARRAY_BUFFER,
		len(triangle)*4,
		unsafe.Pointer(&triangle[0]),
		gl.STATIC_DRAW,
	)
	gl.VertexAttribPointer(0, 3, gl.FLOAT, false, 3*4, gl.PtrOffset(0)) // Stride 3*4 bytes
	gl.EnableVertexAttribArray(0)

	gl.PolygonMode(gl.FRONT_AND_BACK, gl.LINE)

	for !window.ShouldClose() {
		processInput(window)

		// RENDER
		// ------

		gl.ClearColor(0.2, 0.3, 0.3, 1.0)
		gl.Clear(gl.COLOR_BUFFER_BIT)

		// //first
		// gl.UseProgram(shaderProgramOrange)
		// //gl.BindVertexArray(VAO)
		// gl.BindVertexArray(VAOs[0])
		// gl.DrawArrays(gl.TRIANGLES, 0, 3)

		// //second
		// gl.UseProgram(shaderProgramYellow)
		// gl.BindVertexArray(VAOs[1])
		// gl.DrawArrays(gl.TRIANGLES, 0, 3)

		gl.UseProgram(shaderProgram)

		timeValue := glfw.GetTime()
		greenValue := float32(math.Sin(timeValue)/2.0 + 0.5)
		vertexColorLocation := gl.GetUniformLocation(shaderProgram, gl.Str("ourColor\x00"))
		gl.Uniform4f(vertexColorLocation, 0.0, greenValue, 0.0, 1.0)
		// now render the triangle
		gl.BindVertexArray(VAO)
		gl.DrawArrays(gl.TRIANGLES, 0, 3)

		gl.BindVertexArray(VAO)
		gl.DrawArrays(gl.TRIANGLES, 0, 3)

		//glDrawArrays(GL_TRIANGLES, 0, 6); // old
		//gl.DrawElements(gl.TRIANGLES, 6, gl.UNSIGNED_INT, gl.PtrOffset(0))
		//gl.BindVertexArray(0) // no need to unbind it every time

		// GLFW
		// ----

		glfw.PollEvents()
		glfw.GetCurrentContext().SwapBuffers()
	}
	// gl.DeleteVertexArrays(1, &VAOs[0])
	// gl.DeleteBuffers(2, &VBOs[0])
	// gl.DeleteProgram(shaderProgramOrange)
	// gl.DeleteProgram(shaderProgramYellow)
	gl.DeleteVertexArrays(1, &VAO)
	gl.DeleteBuffers(1, &VBO)
	gl.DeleteProgram(shaderProgram)

}

func framebuffer_size_callback(window *glfw.Window, width int, height int) {
	window.SetSize(width, height)
	gl.Viewport(0, 0, int32(width), int32(height))
}

func processInput(window *glfw.Window) {
	if window.GetKey(glfw.KeyEscape) == glfw.Press {
		window.SetShouldClose(true)
	}
}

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
