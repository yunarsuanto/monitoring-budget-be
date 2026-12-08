package utils

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gabriel-vasile/mimetype"
	"github.com/nfnt/resize"
	"github.com/yunarsuanto/tulisanku-be/constants"
)

type LottieAsset struct {
	ID string `json:"id"`
	U  string `json:"u"`
	P  string `json:"p"`
	E  int    `json:"e,omitempty"`
}

type LottieJSON struct {
	V      string        `json:"v"`
	Assets []LottieAsset `json:"assets"`
}

func ResizeImage(data []byte, maxHeight uint) ([]byte, *constants.ErrorResponse) {
	mimeType := http.DetectContentType(data)
	if !InArrayExist(mimeType, constants.JpegMimeType()) {
		return data, nil
	}

	if maxHeight == 0 {
		maxHeight = constants.DefaultMaxImageHeight
	}

	var result []byte
	image, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return result, ErrorInternalServer(err.Error())
	}

	newImage := resize.Resize(0, maxHeight, image, resize.Lanczos3)

	var b bytes.Buffer
	w := bufio.NewWriter(&b)
	err = jpeg.Encode(w, newImage, nil)
	if err != nil {
		return result, ErrorInternalServer(err.Error())
	}
	result = b.Bytes()

	return result, nil
}

func CreateFileFromBytes(data []byte, fileName string) (string, string, *constants.ErrorResponse) {
	var result string

	mimeType := mimetype.Detect(data)

	err := os.WriteFile(fileName, data, 0644)
	if err != nil {
		return result, mimeType.String(), ErrorInternalServer(err.Error())
	}

	file, err := os.Open(fileName)
	if err != nil {
		return result, mimeType.String(), ErrorInternalServer(err.Error())
	}
	defer file.Close()

	buffer := make([]byte, 512)
	_, err = file.Read(buffer)
	if err != nil {
		return result, mimeType.String(), ErrorInternalServer(err.Error())
	}

	result, err = filepath.Abs(fileName)
	if err != nil {
		return result, mimeType.String(), ErrorInternalServer(err.Error())
	}

	newPath := fmt.Sprintf("%s%s", result, mimeType.Extension())
	os.Rename(result, newPath)
	result = newPath

	return result, mimeType.String(), nil
}

func GetFileSize(path string) (int64, *constants.ErrorResponse) {
	var result int64
	fileStat, err := os.Stat(path)
	if err != nil {
		return result, ErrorInternalServer(err.Error())
	}
	return fileStat.Size(), nil
}

func NormalizeLottieZip(zipPath string, destRoot string, animID string, publicBasePath string) (string, error) {

	finalDir := filepath.Join(destRoot, animID)

	_ = os.RemoveAll(finalDir)
	if err := os.MkdirAll(finalDir, os.ModePerm); err != nil {
		return "", err
	}

	if err := extractZip(zipPath, finalDir); err != nil {
		return "", err
	}

	jsonPath := filepath.Join(finalDir, "data.json")
	if _, err := os.Stat(jsonPath); err != nil {
		return "", errors.New("data.json not found")
	}

	if err := rewriteLottieJSON(
		jsonPath,
		jsonPath,
		publicBasePath+"images/",
	); err != nil {
		return "", err
	}
	return jsonPath, nil
}

func extractZip(zipPath, dest string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()
	for _, f := range r.File {
		if strings.HasPrefix(f.Name, "__MACOSX") {
			continue
		}
		fp := filepath.Join(dest, f.Name)
		if !strings.HasPrefix(fp, filepath.Clean(dest)+string(os.PathSeparator)) {
			return errors.New("invalid zip path")
		}
		if f.FileInfo().IsDir() {
			_ = os.MkdirAll(fp, os.ModePerm)
			continue
		}
		_ = os.MkdirAll(filepath.Dir(fp), os.ModePerm)

		dst, err := os.Create(fp)
		if err != nil {
			return err
		}
		src, err := f.Open()
		if err != nil {
			dst.Close()
			return err
		}
		_, err = io.Copy(dst, src)
		dst.Close()
		src.Close()

		if err != nil {
			return err
		}
	}
	return nil
}

func rewriteLottieJSON(srcPath, dstPath, newAssetsBaseURL string) error {
	raw, err := os.ReadFile(srcPath)
	if err != nil {
		return err
	}

	var data map[string]interface{}
	if err := json.Unmarshal(raw, &data); err != nil {
		return err
	}

	// update assets u path tanpa menghapus key lain
	if assets, ok := data["assets"].([]interface{}); ok {
		for _, a := range assets {
			asset, ok := a.(map[string]interface{})
			if !ok {
				continue
			}
			if _, ok := asset["p"]; ok {
				asset["u"] = newAssetsBaseURL
			}
		}
	}

	out, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(dstPath, out, 0644)
}
