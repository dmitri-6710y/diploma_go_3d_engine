package main

import (
	"fmt"
	"unsafe"

	"github.com/go-gl/gl/v3.3-core/gl"
	mathgl "github.com/go-gl/mathgl/mgl32"
)

type Vertex struct {
	Position  mathgl.Vec3
	Normal    mathgl.Vec3
	TexCoords mathgl.Vec2
}

type Texture struct {
	ID   uint32
	Type string
	Path string
}

type Mesh struct {
	Vertices      []Vertex
	Indices       []uint32
	Textures      []Texture
	vao, vbo, ebo uint32
}

func NewMesh(
	vertices []Vertex,
	indices []uint32,
	textures []Texture,
	diffuseColor mathgl.Vec3,
	specularColor mathgl.Vec3,
) *Mesh {
	mesh := Mesh{
		Vertices: vertices,
		Indices:  indices,
		Textures: textures,
	}

	mesh.setup()

	return &mesh
}

func (m *Mesh) Draw(shader *Shader) {
	diffuseNr := 1
	specularNr := 1
	for i := uint32(0); i < uint32(len(m.Textures)); i++ {
		gl.ActiveTexture(gl.TEXTURE0 + i)
		var number string
		name := m.Textures[i].Type

		if name == "texture_diffuse" {
			number = fmt.Sprint(diffuseNr)
			diffuseNr++
		} else if name == "texture_specular" {
			number = fmt.Sprint(specularNr)
			specularNr++
		}

		shader.SetFloat(string("material."+name+number), float32(i))
		gl.BindTexture(gl.TEXTURE_2D, m.Textures[i].ID)
	}
	shader.SetFloat(string("material.shininess"), 32)
	gl.ActiveTexture(gl.TEXTURE0)

	gl.BindVertexArray(m.vao)
	gl.DrawElements(gl.TRIANGLES, int32(len(m.Indices)), gl.UNSIGNED_INT, gl.PtrOffset(0))
	gl.BindVertexArray(0)
	gl.ActiveTexture(gl.TEXTURE0)
}

func (m *Mesh) setup() {
	gl.GenVertexArrays(1, &m.vao)
	gl.GenBuffers(1, &m.vbo)
	gl.GenBuffers(1, &m.ebo)
	gl.BindVertexArray(m.vao)
	gl.BindBuffer(gl.ARRAY_BUFFER, m.vbo)
	gl.BufferData(
		gl.ARRAY_BUFFER, len(m.Vertices)*int(unsafe.Sizeof(Vertex{})),
		gl.Ptr(m.Vertices), gl.STATIC_DRAW,
	)
	gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, m.ebo)
	gl.BufferData(
		gl.ELEMENT_ARRAY_BUFFER, len(m.Indices)*int(unsafe.Sizeof(uint32(0))),
		gl.Ptr(m.Indices), gl.STATIC_DRAW,
	)
	// vertex positions
	gl.EnableVertexAttribArray(0)
	gl.VertexAttribPointer(
		0, 3, gl.FLOAT, false, int32(unsafe.Sizeof(Vertex{})),
		gl.PtrOffset(0),
	)
	// vertex normals
	gl.EnableVertexAttribArray(1)
	gl.VertexAttribPointer(
		1, 3, gl.FLOAT, false, int32(unsafe.Sizeof(Vertex{})),
		gl.PtrOffset(int(unsafe.Offsetof(Vertex{}.Normal))),
	)
	// vertex texture coords
	gl.EnableVertexAttribArray(2)
	gl.VertexAttribPointer(
		2, 2, gl.FLOAT, false, int32(unsafe.Sizeof(Vertex{})),
		gl.PtrOffset(int(unsafe.Offsetof(Vertex{}.TexCoords))),
	)
	gl.BindVertexArray(0)
}
