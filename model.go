package main

import (
	"fmt"
	"path/filepath"

	"github.com/bloeys/assimp-go/asig"
	mathgl "github.com/go-gl/mathgl/mgl32"
)

type Model struct {
	meshes          []Mesh
	textures_loaded []Texture
	directory       string
}

func NewModel(path string) *Model {
	model := Model{}

	model.loadModel(path)

	return &model
}

func (m *Model) Draw(shader *Shader) {
	for i := 0; i < len(m.meshes); i++ {
		m.meshes[i].Draw(shader)
	}
}

func (m *Model) loadModel(path string) {
	scene, release, err := asig.ImportFile(
		path,
		asig.PostProcessTriangulate|asig.PostProcessFlipUVs,
	)

	if err != nil || scene.RootNode == nil {
		fmt.Printf("ERROR::ASSIMP:: %f", err)
		return
	}

	m.directory = filepath.Dir(path)

	m.processNode(scene.RootNode, scene)

	release()
}
func (m *Model) processNode(node *asig.Node, scene *asig.Scene) {
	for i := 0; i < len(node.MeshIndicies); i++ {
		mesh := scene.Meshes[node.MeshIndicies[i]]
		m.meshes = append(m.meshes, m.processMesh(mesh, scene))
	}
	// then do the same for each of its children
	for i := 0; i < len(node.Children); i++ {
		m.processNode(node.Children[i], scene)
	}
}

func (m *Model) processMesh(mesh *asig.Mesh, scene *asig.Scene) Mesh {
	var vertices []Vertex
	var indices []uint32
	var textures []Texture

	for i := 0; i < len(mesh.Vertices); i++ {
		var vertex Vertex

		vertex.Position = mathgl.Vec3{
			mesh.Vertices[i].X(),
			mesh.Vertices[i].Y(),
			mesh.Vertices[i].Z(),
		}

		vertex.Normal = mathgl.Vec3{
			mesh.Normals[i].X(),
			mesh.Normals[i].Y(),
			mesh.Normals[i].Z(),
		}

		if mesh.TexCoords[0] != nil {
			vertex.TexCoords = mathgl.Vec2{
				mesh.TexCoords[0][i].X(),
				mesh.TexCoords[0][i].Y(),
			}
		} else {
			vertex.TexCoords = mathgl.Vec2{0.0, 0.0}
		}

		vertices = append(vertices, vertex)
	}

	for i := 0; i < len(mesh.Faces); i++ {
		face := mesh.Faces[i]

		for j := 0; j < len(face.Indices); j++ {
			indices = append(indices, uint32(face.Indices[j]))
		}
	}

	material := scene.Materials[mesh.MaterialIndex]

	// materal properties
	// ------------------
	// for i := 0; i < len(material.Properties); i++ {
	// 	fmt.Println("Semantic: " + fmt.Sprint(material.Properties[i].Semantic))
	// 	fmt.Println("TypeInfo: " + fmt.Sprint(material.Properties[i].TypeInfo))
	// }

	diffuseMaps := m.loadMaterialTextures(
		material,
		asig.TextureTypeDiffuse,
		"texture_diffuse",
	)
	textures = append(textures, diffuseMaps...)
	specularMaps := m.loadMaterialTextures(
		material,
		asig.TextureTypeSpecular,
		"texture_specular",
	)
	textures = append(textures, specularMaps...)

	return *NewMesh(vertices, indices, textures, mathgl.Vec3{0, 0, 0}, mathgl.Vec3{0, 0, 0})
}

func (m *Model) loadMaterialTextures(
	mat *asig.Material,
	textureType asig.TextureType,
	typeName string,
) []Texture {

	var textures []Texture
	for i := 0; i < asig.GetMaterialTextureCount(mat, textureType); i++ {
		info, _ := asig.GetMaterialTexture(mat, textureType, uint(i))

		skip := false
		for j := 0; j < len(m.textures_loaded); j++ {
			if m.textures_loaded[j].Path == info.Path {
				textures = append(textures, m.textures_loaded[j])
				skip = true
				break
			}
		}
		if !skip {

			texture := Texture{
				ID:   loadTexture(filepath.Join(m.directory, info.Path)),
				Type: typeName,
				Path: info.Path,
			}
			textures = append(textures, texture)
			m.textures_loaded = append(m.textures_loaded, texture)
		}
	}
	return textures
}
