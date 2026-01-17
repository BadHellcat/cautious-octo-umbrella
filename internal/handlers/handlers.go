package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// IndexHandler возвращает HTML форму из файла index.html
func IndexHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

// UploadHandler обрабатывает загрузку файла и выполняет конвертацию
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	// Парсим форму (максимальный размер 10MB)
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "Ошибка при парсинге формы: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Получаем файл из формы
	file, handler, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Ошибка при получении файла: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Читаем данные из файла
	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Ошибка при чтении файла: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Конвертируем данные
	result, err := service.ConvertAuto(string(data))
	if err != nil {
		http.Error(w, "Ошибка при конвертации: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Генерируем имя для нового файла
	ext := filepath.Ext(handler.Filename)
	fileName := time.Now().UTC().String() + ext

	// Создаем локальный файл
	localFile, err := os.Create(fileName)
	if err != nil {
		http.Error(w, "Ошибка при создании файла: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer localFile.Close()

	// Записываем результат в файл
	_, err = localFile.WriteString(result)
	if err != nil {
		http.Error(w, "Ошибка при записи в файл: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Возвращаем результат конвертации
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(result))
}
