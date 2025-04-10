package main

import (
	"fmt"

	"github.com/udhos/gwob"
)

func LoadModel(path string) ([]float32, []uint32, error) {
	options := &gwob.ObjParserOptions{
		LogStats:      true,
		IgnoreNormals: true,
	}

	obj, err := gwob.NewObjFromFile(path, options)
	if err != nil {
		return nil, nil, fmt.Errorf("ошибка загрузки OBJ: %v", err)
	}

	// Создаем плоский массив вершин (только позиции)
	vertices := make([]float32, len(obj.Coord))
	for i, v := range obj.Coord {
		vertices[i] = float32(v)
	}

	// Корректировка индексов (OBJ использует 1-based индексы)
	indices := make([]uint32, len(obj.Indices))
	for i, idx := range obj.Indices {
		indices[i] = uint32(idx) - 1 // Конвертируем в 0-based
	}

	return vertices, indices, nil
}
