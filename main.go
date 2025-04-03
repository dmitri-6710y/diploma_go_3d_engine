package main

import rl "github.com/gen2brain/raylib-go/raylib"

func main() {
	rl.InitWindow(800, 600, "raylib [core] example - basic window")
	defer rl.CloseWindow()

	camera := rl.Camera{
		Position: rl.NewVector3(5, 5, 5),
		Target:   rl.NewVector3(0, 0, 0),
		Up:       rl.NewVector3(0, 1, 0),
		Fovy:     75,
	}

	rl.UpdateCamera(&camera, rl.CameraOrbital)

	rl.SetTargetFPS(60)

	for !rl.WindowShouldClose() {
		// Обновление камеры
		rl.UpdateCamera(&camera, rl.CameraOrbital)

		// Отрисовка
		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		rl.BeginMode3D(camera)

		// Здесь будет 3D-рендеринг
		rl.DrawCube(rl.NewVector3(0, 0, 0), 2, 2, 2, rl.Red)

		rl.EndMode3D()

		// FPS
		rl.DrawFPS(10, 10)
		rl.EndDrawing()
	}
}
