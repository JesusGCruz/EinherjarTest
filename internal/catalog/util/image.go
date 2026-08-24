package util

import "strings"

// Divide el ImageID en sus 2 "partes" separadas por un "/"
// (bucketName/objectName.jpg).
//
//	Retorna:
//	 - bucket name
//	 - object name
func SplitImageKey(id string) (bucketName string, objectName string) {
	parts := make([]string, 2)
	parts = strings.Split(id, "/")
	if len(parts) < 2 {
		return "", ""
	}
	return parts[0], parts[1]
}
