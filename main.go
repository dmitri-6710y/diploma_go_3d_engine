package main

import (
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"math"
	"os"
	"runtime"
	"unsafe"

	gl "github.com/go-gl/gl/v3.3-core/gl"
	glfw "github.com/go-gl/glfw/v3.3/glfw"
	mathgl "github.com/go-gl/mathgl/mgl32"
)

var success int32
var cInfoLog uint8
var infoLog string

const SCR_WIDTH uint = 800
const SCR_HEIGHT uint = 600

var cameraPos mathgl.Vec3 = mathgl.Vec3{0.0, 0.0, 3.0}
var cameraFront mathgl.Vec3 = mathgl.Vec3{0.0, 0.0, -1.0}
var cameraUp mathgl.Vec3 = mathgl.Vec3{0.0, 1.0, 0.0}

var deltaTime float32 = 0.0
var lastFrame float32 = 0.0

var firstMouse bool = true
var yaw float32 = -90.0
var pitch float32 = 0.0
var lastX float32 = float32(SCR_WIDTH) / 2.0
var lastY float32 = float32(SCR_HEIGHT) / 2.0
var fov float32 = 45.0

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
		int(SCR_WIDTH), int(SCR_HEIGHT), "OPENGL RENDERER", nil, nil,
	)
	if err != nil {
		panic(err)
	}

	defer glfw.Terminate()

	window.MakeContextCurrent()

	gl.Init()
	gl.Viewport(0, 0, int32(SCR_WIDTH), int32(SCR_HEIGHT))

	window.SetFramebufferSizeCallback(framebuffer_size_callback)

	window.SetInputMode(glfw.CursorMode, glfw.CursorHidden)
	window.SetCursorPosCallback(mouse_callback)
	window.SetScrollCallback(scroll_callback)

	gl.Enable(gl.DEPTH_TEST)

	// SHADERS SETUP
	// -------------

	ourShader, err := NewShader("shader.vs", "shader.fs")
	if err != nil {
		panic(err)
	}

	vertices := []float32{
		-0.5, -0.5, -0.5, 0.0, 0.0,
		0.5, -0.5, -0.5, 1.0, 0.0,
		0.5, 0.5, -0.5, 1.0, 1.0,
		0.5, 0.5, -0.5, 1.0, 1.0,
		-0.5, 0.5, -0.5, 0.0, 1.0,
		-0.5, -0.5, -0.5, 0.0, 0.0,

		-0.5, -0.5, 0.5, 0.0, 0.0,
		0.5, -0.5, 0.5, 1.0, 0.0,
		0.5, 0.5, 0.5, 1.0, 1.0,
		0.5, 0.5, 0.5, 1.0, 1.0,
		-0.5, 0.5, 0.5, 0.0, 1.0,
		-0.5, -0.5, 0.5, 0.0, 0.0,

		-0.5, 0.5, 0.5, 1.0, 0.0,
		-0.5, 0.5, -0.5, 1.0, 1.0,
		-0.5, -0.5, -0.5, 0.0, 1.0,
		-0.5, -0.5, -0.5, 0.0, 1.0,
		-0.5, -0.5, 0.5, 0.0, 0.0,
		-0.5, 0.5, 0.5, 1.0, 0.0,

		0.5, 0.5, 0.5, 1.0, 0.0,
		0.5, 0.5, -0.5, 1.0, 1.0,
		0.5, -0.5, -0.5, 0.0, 1.0,
		0.5, -0.5, -0.5, 0.0, 1.0,
		0.5, -0.5, 0.5, 0.0, 0.0,
		0.5, 0.5, 0.5, 1.0, 0.0,

		-0.5, -0.5, -0.5, 0.0, 1.0,
		0.5, -0.5, -0.5, 1.0, 1.0,
		0.5, -0.5, 0.5, 1.0, 0.0,
		0.5, -0.5, 0.5, 1.0, 0.0,
		-0.5, -0.5, 0.5, 0.0, 0.0,
		-0.5, -0.5, -0.5, 0.0, 1.0,

		-0.5, 0.5, -0.5, 0.0, 1.0,
		0.5, 0.5, -0.5, 1.0, 1.0,
		0.5, 0.5, 0.5, 1.0, 0.0,
		0.5, 0.5, 0.5, 1.0, 0.0,
		-0.5, 0.5, 0.5, 0.0, 0.0,
		-0.5, 0.5, -0.5, 0.0, 1.0,
	}

	cubePositions := []mathgl.Vec3{
		mathgl.Vec3{0.0, 0.0, 0.0},
		mathgl.Vec3{2.0, 5.0, -15.0},
		mathgl.Vec3{-1.5, -2.2, -2.5},
		mathgl.Vec3{-3.8, -2.0, -12.3},
		mathgl.Vec3{2.4, -0.4, -3.5},
		mathgl.Vec3{-1.7, 3.0, -7.5},
		mathgl.Vec3{1.3, -2.0, -2.5},
		mathgl.Vec3{1.5, 2.0, -2.5},
		mathgl.Vec3{1.5, 0.2, -1.5},
		mathgl.Vec3{-1.3, 1.0, -1.5},
	}
	// indices := []int32{
	// 	0, 1, 3, // first triangle
	// 	1, 2, 3, // second triangle
	// }

	//var VBO, VAO, EBO uint32
	var VBO, VAO uint32

	gl.GenVertexArrays(1, &VAO)
	gl.GenBuffers(1, &VBO)
	// gl.GenBuffers(1, &EBO)

	gl.BindVertexArray(VAO)

	gl.BindBuffer(gl.ARRAY_BUFFER, VBO)
	gl.BufferData(
		gl.ARRAY_BUFFER,
		len(vertices)*4,
		unsafe.Pointer(&vertices[0]),
		gl.STATIC_DRAW,
	)

	// gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, EBO)
	// gl.BufferData(
	// 	gl.ELEMENT_ARRAY_BUFFER,
	// 	len(indices)*4,
	// 	unsafe.Pointer(&indices[0]),
	// 	gl.STATIC_DRAW,
	// )

	gl.VertexAttribPointer(0, 3, gl.FLOAT, false, 5*4, gl.PtrOffset(0))
	gl.EnableVertexAttribArray(0)
	gl.VertexAttribPointer(1, 2, gl.FLOAT, false, 5*4, gl.PtrOffset(3*4))
	gl.EnableVertexAttribArray(1)
	// gl.VertexAttribPointer(2, 2, gl.FLOAT, false, 8*4, gl.PtrOffset(6*4))
	// gl.EnableVertexAttribArray(2)

	// load and create a texture
	// -------------------------
	var texture1, texture2 uint32

	//first
	gl.GenTextures(1, &texture1)
	gl.BindTexture(gl.TEXTURE_2D, texture1) // all upcoming GL_TEXTURE_2D operations now have effect on this texture object
	// set the texture wrapping parameters
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.REPEAT) // set texture wrapping to GL_REPEAT (default wrapping method)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.REPEAT)
	// set texture filtering parameters
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST)

	//loading image
	file, err := os.Open("container.png")
	if err != nil {
		panic(err)
	}
	defer file.Close() // Ensure the file is closed after use

	// Decode the PNG into an image.Image
	data, err := png.Decode(file)
	if err != nil {
		panic(err)
	}
	bounds := data.Bounds()
	rgba := image.NewRGBA(bounds)
	draw.Draw(rgba, bounds, data, bounds.Min, draw.Src)
	width := bounds.Dx()
	height := bounds.Dy()
	for y := 0; y < height/2; y++ {
		topRow := rgba.Pix[y*rgba.Stride : y*rgba.Stride+width*4]
		bottomRow := rgba.Pix[(height-1-y)*rgba.Stride : (height-1-y)*rgba.Stride+width*4]

		// Swap top and bottom rows
		for x := 0; x < width*4; x++ {
			topRow[x], bottomRow[x] = bottomRow[x], topRow[x]
		}
	}

	if data != nil {
		gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA, int32(width), int32(height), 0, gl.RGBA, gl.UNSIGNED_BYTE, unsafe.Pointer(&rgba.Pix[0]))
		gl.GenerateMipmap(gl.TEXTURE_2D)
	} else {
		fmt.Print("Failed to load texture")
	}

	//second
	gl.GenTextures(1, &texture2)
	gl.BindTexture(gl.TEXTURE_2D, texture2) // all upcoming GL_TEXTURE_2D operations now have effect on this texture object
	// set the texture wrapping parameters
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.REPEAT) // set texture wrapping to GL_REPEAT (default wrapping method)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.REPEAT)
	// set texture filtering parameters
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST)

	//loading image
	file2, err := os.Open("dog.png")
	if err != nil {
		panic(err)
	}
	defer file2.Close() // Ensure the file is closed after use

	// Decode the PNG into an image.Image
	data2, err := png.Decode(file2)
	if err != nil {
		panic(err)
	}
	bounds2 := data2.Bounds()
	rgba2 := image.NewRGBA(bounds2)
	draw.Draw(rgba2, bounds2, data2, bounds2.Min, draw.Src)
	width2 := bounds2.Dx()
	height2 := bounds2.Dy()
	for y := 0; y < height2/2; y++ {
		topRow := rgba2.Pix[y*rgba2.Stride : y*rgba2.Stride+width2*4]
		bottomRow := rgba2.Pix[(height2-1-y)*rgba2.Stride : (height2-1-y)*rgba2.Stride+width2*4]

		// Swap top and bottom rows
		for x := 0; x < width2*4; x++ {
			topRow[x], bottomRow[x] = bottomRow[x], topRow[x]
		}
	}

	if data2 != nil {
		gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA, int32(width2), int32(height2), 0, gl.RGBA, gl.UNSIGNED_BYTE, unsafe.Pointer(&rgba2.Pix[0]))
		gl.GenerateMipmap(gl.TEXTURE_2D)
	} else {
		fmt.Print("Failed to load texture")
	}

	// gl.PolygonMode(gl.FRONT_AND_BACK, gl.LINE)

	for !window.ShouldClose() {

		currentFrame := float32(glfw.GetTime())
		deltaTime = currentFrame - lastFrame
		lastFrame = currentFrame

		processInput(window)

		// RENDER
		// ------

		gl.ClearColor(0.2, 0.3, 0.3, 1.0)
		gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)

		gl.ActiveTexture(gl.TEXTURE0)
		gl.BindTexture(gl.TEXTURE_2D, texture1)
		gl.ActiveTexture(gl.TEXTURE1)
		gl.BindTexture(gl.TEXTURE_2D, texture2)

		// TRANSFORM
		// ---------

		ourShader.Use()
		ourShader.SetInt("texture1", 0)
		ourShader.SetInt("texture2", 1)

		// model := mathgl.Ident4()
		// view := mathgl.Ident4()
		view := mathgl.LookAt(
			cameraPos.X(), cameraPos.Y(), cameraPos.Z(),
			cameraPos.X()+cameraFront.X(), cameraPos.Y()+cameraFront.Y(), cameraPos.Z()+cameraFront.Z(),
			cameraUp.X(), cameraUp.Y(), cameraUp.Z(),
		)
		ourShader.SetMat4("view", view)

		projection := mathgl.Perspective(
			mathgl.DegToRad(fov),
			float32(SCR_WIDTH)/float32(SCR_HEIGHT),
			0.1,
			100.0,
		)

		ourShader.SetMat4("projection", projection)
		ourShader.SetMat4("view", view)

		gl.BindVertexArray(VAO)

		for i := 0; i < 10; i++ {
			// calculate the model matrix for each object and pass it to shader before drawing
			model := mathgl.Ident4()
			translation := mathgl.Vec3{cubePositions[i].X(), cubePositions[i].Y(), cubePositions[i].Z()}
			model = model.Mul4(mathgl.Translate3D(translation.X(), translation.Y(), translation.Z()))
			angle := float32(20.0*i + 20)
			model = model.Mul4(mathgl.HomogRotate3DX(mathgl.DegToRad(float32(glfw.GetTime()) * angle)))
			model = model.Mul4(mathgl.HomogRotate3DY(mathgl.DegToRad(float32(glfw.GetTime()) * angle * 0.3)))
			model = model.Mul4(mathgl.HomogRotate3DZ(mathgl.DegToRad(float32(glfw.GetTime()) * angle * 0.5)))
			ourShader.SetMat4("model", model)

			gl.DrawArrays(gl.TRIANGLES, 0, 36)
		}

		// gl.DrawElements(gl.TRIANGLES, 6, gl.UNSIGNED_INT, gl.PtrOffset(0))
		// GLFW
		// ----

		glfw.PollEvents()
		glfw.GetCurrentContext().SwapBuffers()
	}

	gl.DeleteVertexArrays(1, &VAO)
	gl.DeleteBuffers(1, &VBO)
	// gl.DeleteBuffers(1, &EBO)

}

func framebuffer_size_callback(window *glfw.Window, width int, height int) {
	window.SetSize(width, height)
	gl.Viewport(0, 0, int32(width), int32(height))
}

func mouse_callback(window *glfw.Window, xposIn float64, yposIn float64) {
	centerX := float64(SCR_WIDTH) / 2
	centerY := float64(SCR_HEIGHT) / 2
	window.SetCursorPos(centerX, centerY)

	xpos := float32(xposIn)
	ypos := float32(yposIn)

	if firstMouse {
		// Инициализируем начальные значения центра
		lastX = float32(centerX)
		lastY = float32(centerY)
		firstMouse = false
	}

	// Вычисляем смещение относительно предыдущего кадра
	xoffset := xpos - lastX
	yoffset := lastY - ypos // Инвертируем Y, так как координаты экрана идут сверху вниз

	// Обновляем последние позиции мыши на центр
	lastX = float32(centerX)
	lastY = float32(centerY)

	// Применяем чувствительность
	sensitivity := float32(0.1)
	xoffset *= sensitivity
	yoffset *= sensitivity

	// Обновляем углы поворота камеры
	yaw += xoffset
	pitch += yoffset

	// Ограничиваем угол наклона по вертикали
	if pitch > 89.0 {
		pitch = 89.0
	}
	if pitch < -89.0 {
		pitch = -89.0
	}

	front := mathgl.Vec3{
		float32(math.Cos(float64(mathgl.DegToRad(yaw))) * math.Cos(float64(mathgl.DegToRad(pitch)))),
		float32(math.Sin(float64(mathgl.DegToRad(pitch)))),
		float32(math.Sin(float64(mathgl.DegToRad(yaw))) * math.Cos(float64(mathgl.DegToRad(pitch)))),
	}

	cameraFront = front.Normalize()
}

func scroll_callback(window *glfw.Window, xoffset float64, yoffset float64) {
	fov -= float32(yoffset)
	if fov < 1.0 {
		fov = 1.0
	}
	if fov >= 179.0 {
		fov = 179.0
	}
}

func processInput(window *glfw.Window) {
	if window.GetKey(glfw.KeyEscape) == glfw.Press {
		window.SetShouldClose(true)
	}
	cameraSpeed := 2.5 * deltaTime
	if window.GetKey(glfw.KeyW) == glfw.Press {
		cameraPos = cameraPos.Add(cameraFront.Mul(cameraSpeed))
	}
	if window.GetKey(glfw.KeyS) == glfw.Press {
		cameraPos = cameraPos.Sub(cameraFront.Mul(cameraSpeed))
	}
	if window.GetKey(glfw.KeyA) == glfw.Press {
		right := cameraFront.Cross(cameraUp).Normalize()
		cameraPos = cameraPos.Sub(right.Mul(cameraSpeed))
	}
	if window.GetKey(glfw.KeyD) == glfw.Press {
		right := cameraFront.Cross(cameraUp).Normalize()
		cameraPos = cameraPos.Add(right.Mul(cameraSpeed))
	}
}
