package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"finalSixSprint/internal/service"
)

// HomeHandler передаёт клиенту Html файл с формой загрузки
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

// UploadHandler обрабатывает Post-запрос,принимает файл из формы,определяет тип,конвертирует и сохраняет результат
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	// парсинг формы
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "failed to parse form", http.StatusInternalServerError)
		return
	}
	// извлечение файлф из  "myFile"
	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "failed to get file", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// читает весь файл
	content, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "failed to read file", http.StatusInternalServerError)
		return
	}

	// определяет тип и конвертирует
	result, err := service.Convert(string(content))
	if err != nil {
		http.Error(w, "conversion error:"+err.Error(), http.StatusInternalServerError)
		return
	}

	// формирует имя для выходного файла
	ext := filepath.Ext(header.Filename)
	outName := fmt.Sprintf("converted_%s%s", time.Now().UTC().Format("20070102_150405"), ext)
	// создаёт локальный файл и записывает туда результат
	outFile, err := os.Create(outName)

	if err != nil {
		http.Error(w, "failed to create file", http.StatusInternalServerError)
		return
	}
	// закрывает после записи
	defer outFile.Close()

	_, err = outFile.WriteString(result)
	if err != nil {
		http.Error(w, "failed to write result", http.StatusInternalServerError)
		return
	}

	// отправляет сконвертированный текст
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(result))
}
