package main

import (
	"fmt"
	"image"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math"
	"math/rand"
	"os"
	"path"
	"runtime"
	"strings"

	tga "github.com/davehouse/go-targa"

	gl "github.com/go-gl/gl/v3.3-core/gl"
	glfw "github.com/go-gl/glfw/v3.3/glfw"
	mathgl "github.com/go-gl/mathgl/mgl32"
)

type ModelInstance struct {
	Model    *Model
	Position mathgl.Vec3
	Scale    mathgl.Vec3
	Rotation mathgl.Quat
}

type LightType string

const (
	PointLightType LightType = "point"
	SpotLightType  LightType = "spot"
)

type PointLight struct {
	Position mathgl.Vec3
	Color    mathgl.Vec3
}

type SpotLight struct {
	Position    mathgl.Vec3
	Direction   mathgl.Vec3
	Color       mathgl.Vec3
	CutOff      float32
	OuterCutOff float32
}

var pointLights []PointLight
var spotLights []SpotLight

var success int32
var cInfoLog uint8
var infoLog string

const SCR_WIDTH int = 800
const SCR_HEIGHT int = 600

const SHADOW_WIDTH int32 = 8024
const SHADOW_HEIGHT int32 = 8024

var lightDir = mathgl.Vec3{0.6, -0.1, 0.7}
var lightPos = mathgl.Vec3{-6.0, 2.0, -8.0}

var spotLightCutOff = float32(math.Cos(float64(mathgl.DegToRad(12.5))))
var spotLightOuterCutOff = float32(math.Cos(float64(mathgl.DegToRad(15))))

var cameraPos mathgl.Vec3 = mathgl.Vec3{-4.0, 2.0, 0.0}
var cameraFront mathgl.Vec3 = mathgl.Vec3{1.0, 0.0, 1.0}
var cameraUp mathgl.Vec3 = mathgl.Vec3{0.0, 1.0, 0.0}

var deltaTime float32 = 0.0
var lastFrame float32 = 0.0

var firstMouse bool = true
var yaw float32 = -90.0
var pitch float32 = 0.0
var lastX float32 = float32(SCR_WIDTH) / 2.0
var lastY float32 = float32(SCR_HEIGHT) / 2.0
var fov float32 = 45.0
var currentLightPlacementType = PointLightType
var previousMouseState glfw.Action

var quadVAO uint32

func init() {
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
		SCR_WIDTH, SCR_HEIGHT, "OPENGL RENDERER", nil, nil,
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
	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)

	// SHADERS SETUP
	// -------------

	lightShader, err := NewShader("light.vs", "light.fs")
	if err != nil {
		panic(err)
	}
	shadowShader, err := NewShader("shadow.vs", "shadow.fs")
	if err != nil {
		panic(err)
	}
	debugShader, err := NewShader("debug.vs", "debug.fs")
	if err != nil {
		panic(err)
	}

	gl.VertexAttribPointer(0, 3, gl.FLOAT, false, 8*4, gl.PtrOffset(0))
	gl.EnableVertexAttribArray(0)

	gl.VertexAttribPointer(1, 3, gl.FLOAT, false, 8*4, gl.PtrOffset(3*4))
	gl.EnableVertexAttribArray(1)

	gl.VertexAttribPointer(2, 2, gl.FLOAT, false, 8*4, gl.PtrOffset(6*4))
	gl.EnableVertexAttribArray(2)

	// SHADOWS
	// -------

	var depthMapFBO uint32
	gl.GenFramebuffers(1, &depthMapFBO)

	var depthMap uint32
	gl.GenTextures(1, &depthMap)
	gl.BindTexture(gl.TEXTURE_2D, depthMap)
	gl.TexImage2D(
		gl.TEXTURE_2D, 0, gl.DEPTH_COMPONENT, SHADOW_WIDTH, SHADOW_HEIGHT, 0,
		gl.DEPTH_COMPONENT, gl.FLOAT, nil,
	)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_BORDER)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_BORDER)
	borderColor := []float32{0.0, 0.0, 0.0, 1.0}
	gl.TexParameterfv(gl.TEXTURE_2D, gl.TEXTURE_BORDER_COLOR, &borderColor[0])
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_COMPARE_MODE, gl.COMPARE_REF_TO_TEXTURE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_COMPARE_FUNC, gl.LEQUAL)
	fmt.Println(depthMapFBO)
	gl.BindFramebuffer(gl.FRAMEBUFFER, depthMapFBO)
	gl.FramebufferTexture2D(
		gl.FRAMEBUFFER, gl.DEPTH_ATTACHMENT, gl.TEXTURE_2D,
		depthMap, 0,
	)
	gl.DrawBuffer(gl.NONE)
	gl.ReadBuffer(gl.NONE)
	gl.BindFramebuffer(gl.FRAMEBUFFER, 0)

	// MODEL LOADING
	// -------------

	roomModel := NewModel("./assets/rooml4d/L4D_Vannah_Room.obj")
	// planeModel := NewModel("./assets/plane/plane.obj")
	maxwellModel := NewModel("./assets/maxwell/maxwell.obj")
	arrowModel := NewModel("./assets/arrow/arrow.obj")

	for !window.ShouldClose() {

		currentFrame := float32(glfw.GetTime())
		deltaTime = currentFrame - lastFrame
		lastFrame = currentFrame

		processInput(window)

		lightShader.Use()
		lightShader.SetInt("dirLight.shadowMap", 1)
		lightShader.SetInt("spotShadowMap", 2)

		debugShader.Use()
		debugShader.SetInt("depthMap", 0)

		var models []ModelInstance = []ModelInstance{
			{
				Model:    roomModel,
				Position: mathgl.Vec3{0.0, 0.0, 0.0},
				Scale:    mathgl.Vec3{0.7, 0.7, 0.7},
				Rotation: mathgl.QuatIdent(),
			},
			{
				Model:    maxwellModel,
				Position: mathgl.Vec3{-5, 0.7, -6.0},
				Scale:    mathgl.Vec3{0.05, 0.05, 0.05},
				Rotation: mathgl.QuatRotate(
					mathgl.DegToRad(180),
					mathgl.Vec3{0, 1, 0},
				),
			},
			// {
			// 	Model:    planeModel,
			// 	Position: mathgl.Vec3{0.0, -2.0, 0.0},
			// 	Scale:    mathgl.Vec3{1, 1, 1},
			// 	Rotation: mathgl.QuatRotate(0, mathgl.Vec3{0, 0, 0}),
			// },
		}

		// SKY COLOR
		// ------

		gl.ClearColor(0.1, 0.0, 0.0, 1.0)
		gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)

		// SHADOW
		// ------

		// fmt.Printf("CAMERA FRONT + x:%f, y: %f z: %f", cameraFront.X(), cameraFront.Y(), cameraFront.Z())
		// fmt.Printf("CAMERA POS + x:%f, y: %f z: %f", cameraPos.X(), cameraPos.Y(), cameraPos.Z())

		var lightProjection, lightView mathgl.Mat4
		var lightSpaceMatrix mathgl.Mat4
		nearPlane := float32(1.0)
		farPlane := float32(15.5)
		lightProjection = mathgl.Ortho(-20.0, 20.0, -20.0, 20.0, nearPlane, farPlane)
		lightView = mathgl.LookAt(lightPos.X(), lightPos.Y(), lightPos.Z(),
			lightPos.X()+lightDir.X(), lightPos.Y()+lightDir.Y(), lightPos.Z()+lightDir.Z(),
			0, 1, 0)
		lightSpaceMatrix = lightProjection.Mul4(lightView)

		// LIGHTING
		// ---------
		shadowShader.Use()
		shadowShader.SetMat4("lightSpaceMatrix", lightSpaceMatrix)

		gl.Viewport(0, 0, SHADOW_WIDTH, SHADOW_HEIGHT)
		gl.BindFramebuffer(gl.FRAMEBUFFER, depthMapFBO)
		gl.Clear(gl.DEPTH_BUFFER_BIT)
		gl.ActiveTexture(gl.TEXTURE0)

		gl.Disable(gl.CULL_FACE)
		renderScene(models, arrowModel, shadowShader)
		gl.Enable(gl.CULL_FACE)

		gl.BindFramebuffer(gl.FRAMEBUFFER, 0)

		gl.Viewport(0, 0, int32(SCR_WIDTH), int32(SCR_HEIGHT))
		gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
		lightShader.Use()

		lightShader.SetVec3("viewPos", cameraPos)
		lightShader.SetMat4("lightSpaceMatrix", lightSpaceMatrix)

		lightShader.SetVec3("lightDir", lightDir)
		// directional light
		lightShader.SetVec3("dirLight.direction", lightDir)
		lightShader.SetVec3("dirLight.ambient", mathgl.Vec3{0.1, 0.1, 0.1})
		lightShader.SetVec3("dirLight.diffuse", mathgl.Vec3{0.3, 0.3, 0.3})
		lightShader.SetVec3("dirLight.specular", mathgl.Vec3{0.2, 0.2, 0.2})

		// point lights
		lightShader.SetInt("numPointLights", int32(len(pointLights)))
		for i := 0; i < len(pointLights); i++ {
			base := fmt.Sprintf("pointLights[%d]", i)
			light := pointLights[i]

			lightShader.SetVec3(base+".position", light.Position)
			lightShader.SetVec3(base+".ambient", light.Color.Mul(0.1))
			lightShader.SetVec3(base+".diffuse", light.Color)
			lightShader.SetVec3(base+".specular", light.Color)
			lightShader.SetFloat(base+".constant", 0.2)
			lightShader.SetFloat(base+".linear", 0.6)
			lightShader.SetFloat(base+".quadratic", 0.5)
		}

		// spot lights
		lightShader.SetInt("numSpotLights", int32(len(spotLights)))
		for i := 0; i < len(spotLights); i++ {
			base := fmt.Sprintf("spotLights[%d]", i)
			light := spotLights[i]

			lightShader.SetVec3(base+".position", light.Position)
			lightShader.SetVec3(base+".direction", light.Direction)
			lightShader.SetVec3(base+".ambient", light.Color.Mul(0.1))
			lightShader.SetVec3(base+".diffuse", light.Color)
			lightShader.SetVec3(base+".specular", light.Color)
			lightShader.SetFloat(base+".constant", 1.0)
			lightShader.SetFloat(base+".linear", 0.09)
			lightShader.SetFloat(base+".quadratic", 0.032)
			lightShader.SetFloat(base+".cutOff", spotLightCutOff)
			lightShader.SetFloat(base+".outerCutOff", spotLightOuterCutOff)
		}

		// CAMERA
		// ------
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

		if window.GetKey(glfw.KeyL) == glfw.Press {
			view = lightView
			projection = lightProjection
		}

		lightShader.SetMat4("projection", projection)
		lightShader.SetMat4("view", view)

		gl.ActiveTexture(gl.TEXTURE1)
		gl.BindTexture(gl.TEXTURE_2D, depthMap)

		renderScene(models, arrowModel, lightShader)

		gl.BindFramebuffer(gl.FRAMEBUFFER, 0)

		debugShader.Use()
		debugShader.SetFloat("near_plane", nearPlane)
		debugShader.SetFloat("far_plane", farPlane)

		gl.ActiveTexture(gl.TEXTURE0)
		gl.BindTexture(gl.TEXTURE_2D, depthMap)

		gl.BindFramebuffer(gl.FRAMEBUFFER, 0)

		// initQuad()

		// GLFW
		// ----
		glfw.PollEvents()
		glfw.GetCurrentContext().SwapBuffers()
	}

}

func PlaceLight(
	lightType LightType,
	position mathgl.Vec3,
	color mathgl.Vec3,
	direction mathgl.Vec3,
) {
	switch lightType {
	case PointLightType:
		pointLights = append(pointLights, PointLight{
			Position: position,
			Color:    color,
		})
	case SpotLightType:
		spotLights = append(spotLights, SpotLight{
			Position:    position,
			Color:       color,
			Direction:   direction,
			CutOff:      spotLightCutOff,
			OuterCutOff: spotLightOuterCutOff,
		})
	}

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
	currentMouseState := window.GetMouseButton(glfw.MouseButton1)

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
	if window.GetKey(glfw.Key1) == glfw.Press {
		currentLightPlacementType = PointLightType
	}
	if window.GetKey(glfw.Key2) == glfw.Press {
		currentLightPlacementType = SpotLightType
	}
	if currentMouseState == glfw.Release &&
		previousMouseState == glfw.Press {
		var lightPos mathgl.Vec3
		if currentLightPlacementType == PointLightType {
			lightPos = cameraPos.Add(cameraFront.Mul(2.0))
		} else {
			lightPos = cameraPos.Add(cameraFront.Mul(1.0))
		}
		r := rand.Float32()*0.8 + 0.5
		g := rand.Float32()*0.8 + 0.5
		b := rand.Float32()*0.8 + 0.5

		PlaceLight(
			currentLightPlacementType,
			lightPos,
			mathgl.Vec3{r, g, b},
			cameraFront.Normalize(),
		)
	}
	previousMouseState = currentMouseState
}

func loadTexture(filepath string) uint32 {
	var textureID uint32
	gl.GenTextures(1, &textureID)

	file, err := os.Open(filepath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var data image.Image
	switch ext := path.Ext(filepath); strings.ToLower(ext) {
	case ".png":
		data, err = png.Decode(file)
	case ".gif":
		data, err = gif.Decode(file)
	case ".jpg", "jpeg":
		data, err = jpeg.Decode(file)
	case ".tga":
		data, err = tga.Decode(file)
	default:
		data, _, err = image.Decode(file)
	}
	if err != nil {
		panic(err)
	}
	bounds := data.Bounds()
	rgba := image.NewRGBA(bounds)
	draw.Draw(rgba, bounds, data, bounds.Min, draw.Src)
	width := bounds.Dx()
	height := bounds.Dy()

	// Переворот текстуры навсякий случай оставлю тут
	// ----------------------------------------------
	// for y := 0; y < height/2; y++ {
	// 	topRow := rgba.Pix[y*rgba.Stride : y*rgba.Stride+width*4]
	// 	bottomRow := rgba.Pix[(height-1-y)*rgba.Stride : (height-1-y)*rgba.Stride+width*4]

	// 	for x := 0; x < width*4; x++ {
	// 		topRow[x], bottomRow[x] = bottomRow[x], topRow[x]
	// 	}
	// }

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

func initQuad() {
	if quadVAO == 0 {
		// Вершины квада для полноэкранного отображения
		quadVertices := []float32{
			// positions   // texCoords
			-1.0, 1.0, 0.0, 0.0, 1.0,
			-1.0, -1.0, 0.0, 0.0, 0.0,
			1.0, 1.0, 0.0, 1.0, 1.0,
			1.0, -1.0, 0.0, 1.0, 0.0,
		}

		gl.GenVertexArrays(1, &quadVAO)
		var quadVBO uint32
		gl.GenBuffers(1, &quadVBO)
		gl.BindVertexArray(quadVAO)
		gl.BindBuffer(gl.ARRAY_BUFFER, quadVBO)
		gl.BufferData(gl.ARRAY_BUFFER, len(quadVertices)*4, gl.Ptr(quadVertices), gl.STATIC_DRAW)

		// Позиции
		gl.EnableVertexAttribArray(0)
		gl.VertexAttribPointer(0, 3, gl.FLOAT, false, 5*4, gl.PtrOffset(0))
		// Текстурные координаты
		gl.EnableVertexAttribArray(1)
		gl.VertexAttribPointer(1, 2, gl.FLOAT, false, 5*4, gl.PtrOffset(3*4))

		gl.BindBuffer(gl.ARRAY_BUFFER, 0)
	}

	gl.BindVertexArray(quadVAO)
	gl.DrawArrays(gl.TRIANGLE_STRIP, 0, 4)
	gl.BindVertexArray(0)
}

func renderScene(models []ModelInstance, arrowModel *Model, shader *Shader) {
	// // dir light arrow
	// model := mathgl.Ident4()
	// model = model.Mul4(mathgl.Translate3D(0, 0, 0))
	// currentDir := mathgl.Vec3{0, 1, 0}
	// targetDir := lightDir.Normalize()
	// rotation := mathgl.QuatBetweenVectors(currentDir, targetDir)
	// model = model.Mul4(rotation.Mat4())
	// model = model.Mul4(mathgl.Scale3D(10, 10, 10))
	// shader.SetMat4("model", model)
	// arrowModel.Draw(shader)
	for _, instance := range models {
		model := mathgl.Ident4()

		model = model.Mul4(mathgl.Translate3D(
			instance.Position.X(),
			instance.Position.Y(),
			instance.Position.Z(),
		))

		rotationMat := instance.Rotation.Mat4()
		model = model.Mul4(rotationMat)

		model = model.Mul4(mathgl.Scale3D(
			instance.Scale.X(),
			instance.Scale.Y(),
			instance.Scale.Z(),
		))

		shader.SetMat4("model", model)
		fmt.Printf("Model matrix: %v %s\n", model, instance.Model.directory)
		instance.Model.Draw(shader)
	}

}
