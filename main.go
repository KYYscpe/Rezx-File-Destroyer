package main

import (
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const PORT = ":8080"
const DEPLOY_DIR = "./deployments"

func main() {
	// Buat folder penampungan website
	if _, err := os.Stat(DEPLOY_DIR); os.IsNotExist(err) {
		os.Mkdir(DEPLOY_DIR, 0755)
	}

	// 1. Route Dashboard (Halaman Upload)
	http.Handle("/", http.FileServer(http.Dir("./static")))

	// 2. Route buat Membuka Website yang udah dideploy
	http.Handle("/sites/", http.StripPrefix("/sites/", http.FileServer(http.Dir(DEPLOY_DIR))))

	// 3. API Deploy
	http.HandleFunc("/deploy", deployHandler)

	fmt.Println("🔥🔥 REZX VERCEL-KILLER SUDAH DIPERBAIKI! 🔥🔥")
	fmt.Println("👉 DASHBOARD: http://localhost" + PORT)
	fmt.Println("😈 Menunggu project untuk di-deploy...")

	http.ListenAndServe(PORT, nil)
}

func deployHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST only!", http.StatusMethodNotAllowed)
		return
	}

	// Generate ID Unik
	rand.Seed(time.Now().UnixNano())
	siteID := fmt.Sprintf("site-%d", rand.Intn(99999))
	projectPath := filepath.Join(DEPLOY_DIR, siteID)

	// Bikin foldernya
	os.MkdirAll(projectPath, 0755)

	// Parsing Upload (Max 500MB)
	err := r.ParseMultipartForm(500 << 20)
	if err != nil {
		http.Error(w, "File kegedean woi!", http.StatusInternalServerError)
		return
	}

	files := r.MultipartForm.File["files"]
	fmt.Printf("🔥 Menerima Project Baru: %s (%d files)...\n", siteID, len(files))

	for _, handler := range files {
		file, err := handler.Open()
		if err != nil { continue }
		defer file.Close()

		// Ambil path asli
		relPath := handler.Filename
		cleanPath := filepath.FromSlash(relPath) 
		targetPath := filepath.Join(projectPath, cleanPath)

		// Bikin folder sub-direktori
		os.MkdirAll(filepath.Dir(targetPath), 0755)

		// Simpan File
		dst, err := os.Create(targetPath)
		if err != nil { continue }
		defer dst.Close()
		io.Copy(dst, file)
	}

	// Balikin Link Local
	localLink := fmt.Sprintf("http://localhost%s/sites/%s/", PORT, siteID)
	fmt.Fprintf(w, localLink)
	fmt.Println("✅ DEPLOY SUKSES:", siteID)
}