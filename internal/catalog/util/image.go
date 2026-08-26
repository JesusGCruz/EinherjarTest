package util

import (
	"fmt"
	"strings"
)

// Divide el ImageID en sus 2 "partes" separadas por un "/"
// (bucketName/productID/imageID.jpg).
//
//	Retorna:
//	 - bucket name
//	 - object name (productID/imageID.jpg)
func SplitImageKey(id string) (bucketName string, objectName string) {
	parts := make([]string, 0, 3)
	parts = strings.Split(id, "/")
	if len(parts) < 2 {
		return "", ""
	}
	return parts[0], fmt.Sprintf("%v/%v", parts[1], parts[2])
}
