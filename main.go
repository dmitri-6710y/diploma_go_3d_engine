package main

import (
	"math"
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
var lightPos = mathgl.Vec3{1.2, 1.0, 2.0}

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

	lightingShader, err := NewShader("lighting.vs", "lighting.fs")
	if err != nil {
		panic(err)
	}

	lightCubeShader, err := NewShader("light_cube.vs", "light_cube.fs")
	if err != nil {
		panic(err)
	}

	vertices := []float32{
		-0.5, -0.5, -0.5, 0.0, 0.0, -1.0,
		0.5, -0.5, -0.5, 0.0, 0.0, -1.0,
		0.5, 0.5, -0.5, 0.0, 0.0, -1.0,
		0.5, 0.5, -0.5, 0.0, 0.0, -1.0,
		-0.5, 0.5, -0.5, 0.0, 0.0, -1.0,
		-0.5, -0.5, -0.5, 0.0, 0.0, -1.0,

		-0.5, -0.5, 0.5, 0.0, 0.0, 1.0,
		0.5, -0.5, 0.5, 0.0, 0.0, 1.0,
		0.5, 0.5, 0.5, 0.0, 0.0, 1.0,
		0.5, 0.5, 0.5, 0.0, 0.0, 1.0,
		-0.5, 0.5, 0.5, 0.0, 0.0, 1.0,
		-0.5, -0.5, 0.5, 0.0, 0.0, 1.0,

		-0.5, 0.5, 0.5, -1.0, 0.0, 0.0,
		-0.5, 0.5, -0.5, -1.0, 0.0, 0.0,
		-0.5, -0.5, -0.5, -1.0, 0.0, 0.0,
		-0.5, -0.5, -0.5, -1.0, 0.0, 0.0,
		-0.5, -0.5, 0.5, -1.0, 0.0, 0.0,
		-0.5, 0.5, 0.5, -1.0, 0.0, 0.0,

		0.5, 0.5, 0.5, 1.0, 0.0, 0.0,
		0.5, 0.5, -0.5, 1.0, 0.0, 0.0,
		0.5, -0.5, -0.5, 1.0, 0.0, 0.0,
		0.5, -0.5, -0.5, 1.0, 0.0, 0.0,
		0.5, -0.5, 0.5, 1.0, 0.0, 0.0,
		0.5, 0.5, 0.5, 1.0, 0.0, 0.0,

		-0.5, -0.5, -0.5, 0.0, -1.0, 0.0,
		0.5, -0.5, -0.5, 0.0, -1.0, 0.0,
		0.5, -0.5, 0.5, 0.0, -1.0, 0.0,
		0.5, -0.5, 0.5, 0.0, -1.0, 0.0,
		-0.5, -0.5, 0.5, 0.0, -1.0, 0.0,
		-0.5, -0.5, -0.5, 0.0, -1.0, 0.0,

		-0.5, 0.5, -0.5, 0.0, 1.0, 0.0,
		0.5, 0.5, -0.5, 0.0, 1.0, 0.0,
		0.5, 0.5, 0.5, 0.0, 1.0, 0.0,
		0.5, 0.5, 0.5, 0.0, 1.0, 0.0,
		-0.5, 0.5, 0.5, 0.0, 1.0, 0.0,
		-0.5, 0.5, -0.5, 0.0, 1.0, 0.0,
	}

	var VBO, lightCubeVAO, cubeVAO uint32

	// Создание VAO и VBO для куба
	gl.GenVertexArrays(1, &cubeVAO)
	gl.GenBuffers(1, &VBO)

	// Привязка VAO куба
	gl.BindVertexArray(cubeVAO)

	// Привязка и заполнение VBO
	gl.BindBuffer(gl.ARRAY_BUFFER, VBO)
	gl.BufferData(gl.ARRAY_BUFFER, len(vertices)*4, unsafe.Pointer(&vertices[0]), gl.STATIC_DRAW)

	// Настройка атрибута вершин
	gl.VertexAttribPointer(0, 3, gl.FLOAT, false, 6*4, gl.PtrOffset(0))
	gl.EnableVertexAttribArray(0)

	gl.VertexAttribPointer(1, 3, gl.FLOAT, false, 6*4, gl.PtrOffset(3*4))
	gl.EnableVertexAttribArray(1)

	// Создание VAO для источника света
	gl.GenVertexArrays(1, &lightCubeVAO)
	gl.BindVertexArray(lightCubeVAO)

	// Привязка того же VBO
	gl.BindBuffer(gl.ARRAY_BUFFER, VBO)

	// Настройка атрибута вершин для источника света
	gl.VertexAttribPointer(0, 3, gl.FLOAT, false, 6*4, gl.PtrOffset(0))
	gl.EnableVertexAttribArray(0)

	for !window.ShouldClose() {

		currentFrame := float32(glfw.GetTime())
		deltaTime = currentFrame - lastFrame
		lastFrame = currentFrame
		lightColor := mathgl.Vec3{
			float32(math.Sin(float64(currentFrame) * 2.0)),
			float32(math.Sin(float64(currentFrame) * 0.7)),
			float32(math.Sin(float64(currentFrame) * 1.3)),
		}
		diffuseColor := lightColor.Mul(0.5)
		ambientColor := lightColor.Mul(0.2)

		processInput(window)

		// RENDER
		// ------

		gl.ClearColor(0.1, 0.0, 0.0, 1.0)
		gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)

		// TRANSFORM
		// ---------

		lightingShader.Use()
		lightingShader.SetVec3("material.ambient", mathgl.Vec3{0.85, 0.85, 0.85})
		lightingShader.SetVec3("material.diffuse", mathgl.Vec3{1.0, 0.5, 0.31})
		lightingShader.SetVec3("material.specular", mathgl.Vec3{0.5, 0.5, 0.5})
		lightingShader.SetFloat("material.shininess", 16.0)
		lightingShader.SetVec3("light.ambient", ambientColor)
		lightingShader.SetVec3("light.diffuse", diffuseColor)
		lightingShader.SetVec3("light.specular", mathgl.Vec3{1.0, 0.0, 0.0})
		lightingShader.SetVec3("light.position", lightPos)
		lightingShader.SetVec3("viewPos", cameraPos)

		view := mathgl.LookAt(
			cameraPos.X(), cameraPos.Y(), cameraPos.Z(),
			cameraPos.X()+cameraFront.X(), cameraPos.Y()+cameraFront.Y(), cameraPos.Z()+cameraFront.Z(),
			cameraUp.X(), cameraUp.Y(), cameraUp.Z(),
		)

		projection := mathgl.Perspective(
			mathgl.DegToRad(fov),
			float32(SCR_WIDTH)/float32(SCR_HEIGHT),
			0.1,
			100.0,
		)

		lightingShader.SetMat4("projection", projection)
		lightingShader.SetMat4("view", view)

		model := mathgl.Ident4()
		lightingShader.SetMat4("model", model)

		gl.BindVertexArray(cubeVAO)
		gl.DrawArrays(gl.TRIANGLES, 0, 36)

		lightCubeShader.Use()
		lightCubeShader.SetMat4("projection", projection)
		lightCubeShader.SetMat4("view", view)
		model = mathgl.Ident4()
		modifiedX := float32(math.Cos(float64(currentFrame)*2 + 30))
		modifiedY := float32(math.Cos(float64(currentFrame)*2 + 30))
		modifiedZ := float32(math.Cos(float64(currentFrame) * 2))
		lightPos = mathgl.Vec3{modifiedX, modifiedY, modifiedZ}
		//translation := mathgl.Vec3{lightPos.X(), lightPos.Y(), lightPos.Z()}
		model = model.Mul4(mathgl.Translate3D(lightPos.X(), lightPos.Y(), lightPos.Z()))
		model = model.Mul4(mathgl.Scale3D(0.2, 0.2, 0.2))
		lightCubeShader.SetMat4("model", model)

		gl.BindVertexArray(lightCubeVAO)
		gl.DrawArrays(gl.TRIANGLES, 0, 36)

		// gl.DrawElements(gl.TRIANGLES, 6, gl.UNSIGNED_INT, gl.PtrOffset(0))
		// GLFW
		// ----

		glfw.PollEvents()
		glfw.GetCurrentContext().SwapBuffers()
	}

	gl.DeleteVertexArrays(1, &cubeVAO)
	gl.DeleteVertexArrays(1, &lightCubeVAO)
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
