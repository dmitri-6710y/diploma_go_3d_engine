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

	modelVertices, modelIndices, err := LoadModel("model.obj")
	if err != nil {
		panic(err)
	}

	var VBO, VAO, EBO uint32

	gl.GenVertexArrays(1, &VAO)
	gl.GenBuffers(1, &VBO)
	gl.GenBuffers(1, &EBO)

	gl.BindVertexArray(VAO)

	gl.BindBuffer(gl.ARRAY_BUFFER, VBO)
	gl.BufferData(
		gl.ARRAY_BUFFER,
		len(modelVertices)*4,
		gl.Ptr(modelVertices),
		gl.STATIC_DRAW,
	)

	gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, EBO)
	gl.BufferData(
		gl.ELEMENT_ARRAY_BUFFER,
		len(modelIndices)*4,
		unsafe.Pointer(&modelIndices[0]),
		gl.STATIC_DRAW,
	)

	stride := int32(3 * 4) // 3 позиции + 2 UV + 3 нормали
	gl.VertexAttribPointer(0, 3, gl.FLOAT, false, stride, gl.PtrOffset(0))
	gl.EnableVertexAttribArray(0)
	gl.VertexAttribPointer(1, 2, gl.FLOAT, false, stride, gl.PtrOffset(3*4))
	gl.EnableVertexAttribArray(1)

	// load and create a texture
	// -------------------------
	var textureFloor, textureModel uint32

	textureFloor = createTexture("brick.png")

	textureModel = createTexture("marble.png")

	floorVertices := []float32{
		// Пол
		-5.0, -1.0, -5.0, 0.0, 0.0,
		5.0, -1.0, -5.0, 10.0, 0.0,
		5.0, -1.0, 5.0, 10.0, 10.0,
		-5.0, -1.0, 5.0, 0.0, 10.0,

		-5.0, -1.0, 5.0, 0.0, 0.0,
		5.0, -1.0, 5.0, 10.0, 0.0,
		5.0, 4.0, 5.0, 10.0, 5.0,
		-5.0, 4.0, 5.0, 0.0, 5.0,

		// Правая стена
		5.0, -1.0, -5.0, 0.0, 0.0,
		5.0, -1.0, 5.0, 10.0, 0.0,
		5.0, 4.0, 5.0, 10.0, 5.0,
		5.0, 4.0, -5.0, 0.0, 5.0,
	}
	floorIndices := []uint32{
		0, 1, 2, 0, 2, 3, // Пол
		4, 5, 6, 4, 6, 7, // Задняя стена
		8, 9, 10, 8, 10, 11, // Правая стена
	}

	var floorVAO, floorVBO, floorEBO uint32
	gl.GenVertexArrays(1, &floorVAO)
	gl.GenBuffers(1, &floorVBO)
	gl.GenBuffers(1, &floorEBO)

	gl.BindVertexArray(floorVAO)
	gl.BindBuffer(gl.ARRAY_BUFFER, floorVBO)
	gl.BufferData(gl.ARRAY_BUFFER, len(floorVertices)*4, gl.Ptr(floorVertices), gl.STATIC_DRAW)

	gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, floorEBO)
	gl.BufferData(gl.ELEMENT_ARRAY_BUFFER, len(floorIndices)*4, gl.Ptr(floorIndices), gl.STATIC_DRAW)

	gl.VertexAttribPointer(0, 3, gl.FLOAT, false, 5*4, nil)
	gl.EnableVertexAttribArray(0)
	gl.VertexAttribPointer(1, 2, gl.FLOAT, false, 5*4, gl.PtrOffset(3*4))
	gl.EnableVertexAttribArray(1)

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

		gl.ActiveTexture(gl.TEXTURE1)
		gl.BindTexture(gl.TEXTURE_2D, textureModel)

		// TRANSFORM
		// ---------

		ourShader.Use()
		gl.ActiveTexture(gl.TEXTURE0)
		gl.BindTexture(gl.TEXTURE_2D, textureFloor)
		ourShader.SetInt("texture_diffuse", 0)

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

		gl.BindVertexArray(floorVAO)
		model := mathgl.Ident4()
		ourShader.SetMat4("model", model)
		gl.DrawElements(gl.TRIANGLES, int32(len(floorIndices)), gl.UNSIGNED_INT, nil)

		gl.ActiveTexture(gl.TEXTURE0)
		gl.BindTexture(gl.TEXTURE_2D, textureModel)
		ourShader.SetInt("texture_diffuse", 0)

		gl.BindVertexArray(VAO)
		modelModel := mathgl.Ident4()
		ourShader.SetMat4("model", modelModel)

		modelModel = mathgl.Ident4().
			Mul4(mathgl.Translate3D(0.0, 0.0, 0.0)).
			Mul4(mathgl.HomogRotate3D(mathgl.DegToRad(float32(glfw.GetTime()*100)), mathgl.Vec3{0, 1, 0}))
		ourShader.SetMat4("model", modelModel)
		gl.DrawElements(gl.TRIANGLES, int32(len(modelIndices)), gl.UNSIGNED_INT, nil)

		// GLFW
		// ----

		glfw.PollEvents()
		glfw.GetCurrentContext().SwapBuffers()
	}

	gl.DeleteVertexArrays(1, &VAO)
	gl.DeleteBuffers(1, &VBO)
	gl.DeleteBuffers(1, &EBO)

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

func createTexture(imagePath string) uint32 {
	var textureID uint32
	gl.GenTextures(1, &textureID)
	gl.BindTexture(gl.TEXTURE_2D, textureID)

	// Set texture parameters
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.REPEAT)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.REPEAT)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST)

	// Load image file
	file, err := os.Open(imagePath)
	if err != nil {
		panic(fmt.Sprintf("Failed to open texture file %s: %v", imagePath, err))
	}
	defer file.Close()

	// Decode PNG image
	img, err := png.Decode(file)
	if err != nil {
		panic(fmt.Sprintf("Failed to decode PNG for %s: %v", imagePath, err))
	}

	// Convert to RGBA and flip vertically
	bounds := img.Bounds()
	rgba := image.NewRGBA(bounds)
	draw.Draw(rgba, bounds, img, bounds.Min, draw.Src)
	flipImageVertical(rgba)

	// Upload texture data
	gl.TexImage2D(
		gl.TEXTURE_2D,
		0,
		gl.RGBA,
		int32(bounds.Dx()),
		int32(bounds.Dy()),
		0,
		gl.RGBA,
		gl.UNSIGNED_BYTE,
		unsafe.Pointer(&rgba.Pix[0]),
	)
	gl.GenerateMipmap(gl.TEXTURE_2D)

	return textureID
}

// Вспомогательная функция для вертикального переворота изображения
func flipImageVertical(img *image.RGBA) {
	width := img.Bounds().Dx()
	height := img.Bounds().Dy()
	stride := img.Stride

	for y := 0; y < height/2; y++ {
		topRow := img.Pix[y*stride : y*stride+width*4]
		bottomRow := img.Pix[(height-1-y)*stride : (height-1-y)*stride+width*4]

		for x := 0; x < width*4; x++ {
			topRow[x], bottomRow[x] = bottomRow[x], topRow[x]
		}
	}
}
