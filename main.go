package main

import (
	"runtime"
	"unsafe"

	gl "github.com/go-gl/gl/v3.3-core/gl"
	glfw "github.com/go-gl/glfw/v3.3/glfw"
)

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

	ourShader, err := NewShader("shader.vs", "shader.fs")
	if err != nil {
		panic(err)
	}

	vertices := []float32{
		// positions 	// colors
		0.5, -0.5, 0.0, 1.0, 0.0, 0.0, // bottom right
		-0.5, -0.5, 0.0, 0.0, 1.0, 0.0, // bottom left
		0.0, 0.5, 0.0, 0.0, 0.0, 1.0, // top
	}

	var VBO, VAO uint32

	gl.GenVertexArrays(1, &VAO)
	gl.GenBuffers(1, &VBO)

	gl.BindVertexArray(VAO)

	gl.BindBuffer(gl.ARRAY_BUFFER, VBO)
	gl.BufferData(
		gl.ARRAY_BUFFER,
		len(vertices)*4,
		unsafe.Pointer(&vertices[0]),
		gl.STATIC_DRAW,
	)

	gl.VertexAttribPointer(0, 3, gl.FLOAT, false, 6*4, gl.PtrOffset(0)) // Stride 3*4 bytes
	gl.EnableVertexAttribArray(0)
	gl.VertexAttribPointer(1, 3, gl.FLOAT, false, 6*4, gl.PtrOffset(3*4)) // Stride 3*4 bytes
	gl.EnableVertexAttribArray(1)

	//gl.PolygonMode(gl.FRONT_AND_BACK, gl.LINE)

	for !window.ShouldClose() {
		processInput(window)

		// RENDER
		// ------

		gl.ClearColor(0.2, 0.3, 0.3, 1.0)
		gl.Clear(gl.COLOR_BUFFER_BIT)

		ourShader.Use()
		gl.BindVertexArray(VAO)
		gl.DrawArrays(gl.TRIANGLES, 0, 3)

		// GLFW
		// ----

		glfw.PollEvents()
		glfw.GetCurrentContext().SwapBuffers()
	}

	gl.DeleteVertexArrays(1, &VAO)
	gl.DeleteBuffers(1, &VBO)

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
