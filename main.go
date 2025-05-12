package main

import (
	"fmt"
	"image"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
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

	// lightCubeShader, err := NewShader("light_cube.vs", "light_cube.fs")
	// if err != nil {
	// 	panic(err)
	// }

	vertices := []float32{
		-0.5, -0.5, -0.5, 0.0, 0.0, -1.0, 0.0, 0.0,
		0.5, -0.5, -0.5, 0.0, 0.0, -1.0, 1.0, 0.0,
		0.5, 0.5, -0.5, 0.0, 0.0, -1.0, 1.0, 1.0,
		0.5, 0.5, -0.5, 0.0, 0.0, -1.0, 1.0, 1.0,
		-0.5, 0.5, -0.5, 0.0, 0.0, -1.0, 0.0, 1.0,
		-0.5, -0.5, -0.5, 0.0, 0.0, -1.0, 0.0, 0.0,

		-0.5, -0.5, 0.5, 0.0, 0.0, 1.0, 0.0, 0.0,
		0.5, -0.5, 0.5, 0.0, 0.0, 1.0, 1.0, 0.0,
		0.5, 0.5, 0.5, 0.0, 0.0, 1.0, 1.0, 1.0,
		0.5, 0.5, 0.5, 0.0, 0.0, 1.0, 1.0, 1.0,
		-0.5, 0.5, 0.5, 0.0, 0.0, 1.0, 0.0, 1.0,
		-0.5, -0.5, 0.5, 0.0, 0.0, 1.0, 0.0, 0.0,

		-0.5, 0.5, 0.5, -1.0, 0.0, 0.0, 1.0, 0.0,
		-0.5, 0.5, -0.5, -1.0, 0.0, 0.0, 1.0, 1.0,
		-0.5, -0.5, -0.5, -1.0, 0.0, 0.0, 0.0, 1.0,
		-0.5, -0.5, -0.5, -1.0, 0.0, 0.0, 0.0, 1.0,
		-0.5, -0.5, 0.5, -1.0, 0.0, 0.0, 0.0, 0.0,
		-0.5, 0.5, 0.5, -1.0, 0.0, 0.0, 1.0, 0.0,

		0.5, 0.5, 0.5, 1.0, 0.0, 0.0, 1.0, 0.0,
		0.5, 0.5, -0.5, 1.0, 0.0, 0.0, 1.0, 1.0,
		0.5, -0.5, -0.5, 1.0, 0.0, 0.0, 0.0, 1.0,
		0.5, -0.5, -0.5, 1.0, 0.0, 0.0, 0.0, 1.0,
		0.5, -0.5, 0.5, 1.0, 0.0, 0.0, 0.0, 0.0,
		0.5, 0.5, 0.5, 1.0, 0.0, 0.0, 1.0, 0.0,

		-0.5, -0.5, -0.5, 0.0, -1.0, 0.0, 0.0, 1.0,
		0.5, -0.5, -0.5, 0.0, -1.0, 0.0, 1.0, 1.0,
		0.5, -0.5, 0.5, 0.0, -1.0, 0.0, 1.0, 0.0,
		0.5, -0.5, 0.5, 0.0, -1.0, 0.0, 1.0, 0.0,
		-0.5, -0.5, 0.5, 0.0, -1.0, 0.0, 0.0, 0.0,
		-0.5, -0.5, -0.5, 0.0, -1.0, 0.0, 0.0, 1.0,

		-0.5, 0.5, -0.5, 0.0, 1.0, 0.0, 0.0, 1.0,
		0.5, 0.5, -0.5, 0.0, 1.0, 0.0, 1.0, 1.0,
		0.5, 0.5, 0.5, 0.0, 1.0, 0.0, 1.0, 0.0,
		0.5, 0.5, 0.5, 0.0, 1.0, 0.0, 1.0, 0.0,
		-0.5, 0.5, 0.5, 0.0, 1.0, 0.0, 0.0, 0.0,
		-0.5, 0.5, -0.5, 0.0, 1.0, 0.0, 0.0, 1.0,
	}

	// cubePositions := []mathgl.Vec3{
	// 	{0.0, 0.0, 0.0},
	// 	{2.0, 5.0, -15.0},
	// 	{-1.5, -2.2, -2.5},
	// 	{-3.8, -2.0, -12.3},
	// 	{2.4, -0.4, -3.5},
	// 	{-1.7, 3.0, -7.5},
	// 	{1.3, -2.0, -2.5},
	// 	{1.5, 2.0, -2.5},
	// 	{1.5, 0.2, -1.5},
	// 	{-1.3, 1.0, -1.5},
	// }

	// pointLightPositions := []mathgl.Vec3{
	// 	{0.7, 0.2, 2.0},
	// 	{2.3, -3.3, -4.0},
	// 	{-4.0, 2.0, -12.0},
	// 	{0.0, 0.0, -3.0},
	// }

	var VBO, lightCubeVAO, cubeVAO uint32

	gl.GenVertexArrays(1, &cubeVAO)
	gl.GenBuffers(1, &VBO)

	gl.BindVertexArray(cubeVAO)

	gl.BindBuffer(gl.ARRAY_BUFFER, VBO)
	gl.BufferData(gl.ARRAY_BUFFER, len(vertices)*4, unsafe.Pointer(&vertices[0]), gl.STATIC_DRAW)

	gl.VertexAttribPointer(0, 3, gl.FLOAT, false, 8*4, gl.PtrOffset(0))
	gl.EnableVertexAttribArray(0)

	gl.VertexAttribPointer(1, 3, gl.FLOAT, false, 8*4, gl.PtrOffset(3*4))
	gl.EnableVertexAttribArray(1)

	gl.VertexAttribPointer(2, 2, gl.FLOAT, false, 8*4, gl.PtrOffset(6*4))
	gl.EnableVertexAttribArray(2)

	// gl.GenVertexArrays(1, &lightCubeVAO)
	// gl.BindVertexArray(lightCubeVAO)

	gl.BindBuffer(gl.ARRAY_BUFFER, VBO)

	gl.VertexAttribPointer(0, 3, gl.FLOAT, false, 8*4, gl.PtrOffset(0))
	gl.EnableVertexAttribArray(0)

	// diffuseMap := loadTexture("dog.png")
	// specularMap := loadTexture("container.png")

	ourModel := NewModel("./backpack/backpack.obj")

	for !window.ShouldClose() {

		currentFrame := float32(glfw.GetTime())
		deltaTime = currentFrame - lastFrame
		lastFrame = currentFrame

		processInput(window)

		// RENDER
		// ------

		gl.ClearColor(0.1, 0.0, 0.0, 1.0)
		gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)

		// TRANSFORM
		// ---------
		lightingShader.Use()
		// lightingShader.SetInt("material.diffuse", 0)
		// lightingShader.SetInt("material.specular", 1)
		// lightingShader.SetFloat("material.shininess", 32.0)
		// lightingShader.SetVec3("viewPos", cameraPos)
		// lightingShader.SetVec3("viewPos", cameraPos)

		// // directional light
		// lightingShader.SetVec3("dirLight.direction", mathgl.Vec3{-0.2, -1.0, -0.3})
		// lightingShader.SetVec3("dirLight.ambient", mathgl.Vec3{0.05, 0.05, 0.05})
		// lightingShader.SetVec3("dirLight.diffuse", mathgl.Vec3{0.4, 0.4, 0.4})
		// lightingShader.SetVec3("dirLight.specular", mathgl.Vec3{0.5, 0.5, 0.5})
		// // point light 1
		// lightingShader.SetVec3("pointLights[0].position", pointLightPositions[0])
		// lightingShader.SetVec3("pointLights[0].ambient", mathgl.Vec3{0.05, 0.05, 0.05})
		// lightingShader.SetVec3("pointLights[0].diffuse", mathgl.Vec3{0.8, 0.8, 0.8})
		// lightingShader.SetVec3("pointLights[0].specular", mathgl.Vec3{1.0, 1.0, 1.0})
		// lightingShader.SetFloat("pointLights[0].constant", 1.0)
		// lightingShader.SetFloat("pointLights[0].linear", 0.09)
		// lightingShader.SetFloat("pointLights[0].quadratic", 0.032)
		// // point light 2
		// lightingShader.SetVec3("pointLights[1].position", pointLightPositions[1])
		// lightingShader.SetVec3("pointLights[1].ambient", mathgl.Vec3{0.05, 0.05, 0.05})
		// lightingShader.SetVec3("pointLights[1].diffuse", mathgl.Vec3{0.8, 0.8, 0.8})
		// lightingShader.SetVec3("pointLights[1].specular", mathgl.Vec3{1.0, 1.0, 1.0})
		// lightingShader.SetFloat("pointLights[1].constant", 1.0)
		// lightingShader.SetFloat("pointLights[1].linear", 0.09)
		// lightingShader.SetFloat("pointLights[1].quadratic", 0.032)
		// // point light 3
		// lightingShader.SetVec3("pointLights[2].position", pointLightPositions[2])
		// lightingShader.SetVec3("pointLights[2].ambient", mathgl.Vec3{0.05, 0.05, 0.05})
		// lightingShader.SetVec3("pointLights[2].diffuse", mathgl.Vec3{0.8, 0.8, 0.8})
		// lightingShader.SetVec3("pointLights[2].specular", mathgl.Vec3{1.0, 1.0, 1.0})
		// lightingShader.SetFloat("pointLights[2].constant", 1.0)
		// lightingShader.SetFloat("pointLights[2].linear", 0.09)
		// lightingShader.SetFloat("pointLights[2].quadratic", 0.032)
		// // point light 4
		// lightingShader.SetVec3("pointLights[3].position", pointLightPositions[3])
		// lightingShader.SetVec3("pointLights[3].ambient", mathgl.Vec3{0.05, 0.05, 0.05})
		// lightingShader.SetVec3("pointLights[3].diffuse", mathgl.Vec3{0.8, 0.8, 0.8})
		// lightingShader.SetVec3("pointLights[3].specular", mathgl.Vec3{1.0, 1.0, 1.0})
		// lightingShader.SetFloat("pointLights[3].constant", 1.0)
		// lightingShader.SetFloat("pointLights[3].linear", 0.09)
		// lightingShader.SetFloat("pointLights[3].quadratic", 0.032)
		// // spotLight
		// lightingShader.SetVec3("spotLight.position", cameraPos)
		// lightingShader.SetVec3("spotLight.direction", cameraFront)
		// lightingShader.SetVec3("spotLight.ambient", mathgl.Vec3{0.0, 0.0, 0.0})
		// lightingShader.SetVec3("spotLight.diffuse", mathgl.Vec3{1.0, 1.0, 1.0})
		// lightingShader.SetVec3("spotLight.specular", mathgl.Vec3{1.0, 1.0, 1.0})
		// lightingShader.SetFloat("spotLight.constant", 1.0)
		// lightingShader.SetFloat("spotLight.linear", 0.09)
		// lightingShader.SetFloat("spotLight.quadratic", 0.032)
		// lightingShader.SetFloat("spotLight.cutOff", float32(math.Cos(float64(mathgl.DegToRad(12.5)))))
		// lightingShader.SetFloat("spotLight.outerCutOff", float32(math.Cos(float64(mathgl.DegToRad(15)))))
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

		// for i := 0; i < 10; i++ {
		// 	model := mathgl.Ident4()
		// 	model = model.Mul4(mathgl.Translate3D(
		// 		cubePositions[i].X(),
		// 		cubePositions[i].Y(),
		// 		cubePositions[i].Z(),
		// 	))
		// 	angle := float32(20.0 * i)
		// 	model = model.Mul4(mathgl.HomogRotate3D(mathgl.DegToRad(angle), mathgl.Vec3{1.0, 0.3, 0.5}))
		// 	lightingShader.SetMat4("model", model)
		// 	gl.DrawArrays(gl.TRIANGLES, 0, 36)
		// }

		model := mathgl.Ident4()
		model = model.Mul4(mathgl.Translate3D(0.0, 0.0, 0.0))
		model = model.Mul4(mathgl.Scale3D(1.0, 1.0, 1.0))
		lightingShader.SetMat4("model", model)
		ourModel.Draw(lightingShader)

		// lightCubeShader.Use()
		// lightCubeShader.SetMat4("projection", projection)
		// lightCubeShader.SetMat4("view", view)

		// for i := 0; i < 4; i++ {
		// 	model := mathgl.Ident4()
		// 	//translation := mathgl.Vec3{lightPos.X(), lightPos.Y(), lightPos.Z()}
		// 	model = model.Mul4(mathgl.Translate3D(
		// 		pointLightPositions[i].X(),
		// 		pointLightPositions[i].Y(),
		// 		pointLightPositions[i].Z(),
		// 	))
		// 	model = model.Mul4(mathgl.Scale3D(0.2, 0.2, 0.2))
		// 	lightCubeShader.SetMat4("model", model)
		// 	gl.DrawArrays(gl.TRIANGLES, 0, 36)
		// }

		// gl.BindVertexArray(lightCubeVAO)
		// gl.DrawArrays(gl.TRIANGLES, 0, 36)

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

func loadTexture(filepath string) uint32 {
	var textureID uint32
	gl.GenTextures(1, &textureID)

	file, err := os.Open(filepath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	data, _, err := image.Decode(file)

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

		for x := 0; x < width*4; x++ {
			topRow[x], bottomRow[x] = bottomRow[x], topRow[x]
		}
	}

	gl.BindTexture(gl.TEXTURE_2D, textureID)
	if data != nil {
		gl.TexImage2D(
			gl.TEXTURE_2D,
			0,
			gl.RGBA,
			int32(width),
			int32(height),
			0,
			gl.RGBA,
			gl.UNSIGNED_BYTE,
			gl.Ptr(rgba.Pix),
		)
		gl.GenerateMipmap(gl.TEXTURE_2D)
	} else {
		fmt.Print("Failed to load texture")
	}

	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.REPEAT)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.REPEAT)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR_MIPMAP_LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR)

	return textureID
}
