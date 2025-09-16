package handlers

import (
	"fmt"
	"io"
	"net/http"
)

// helloHandlerという名前でハンドラを定義
func HelloHandler(w http.ResponseWriter, req *http.Request) {
	// ハンドラの処理内容
	// もし、reqの中のMethodフィールドがGETなら
	if req.Method == http.MethodGet {
		io.WriteString(w, "Hello, World!\n")
	}else{
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
	}
}

func PostArticleHandler(w http.ResponseWriter, req *http.Request) {
	if req.Method == http.MethodPost {
		io.WriteString(w, "Post Article...\n")
	}else{
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
	}
}

func ArticleListHandler(w http.ResponseWriter, req *http.Request) {
	if req.Method == http.MethodGet {
		io.WriteString(w, "Article List\n")
	}else{
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
	}
}

func ArticleDetaleHandler(w http.ResponseWriter, req *http.Request) {
	if req.Method == http.MethodGet {
		articleID := 1
		resString := fmt.Sprintf("Article No.%d\n", articleID)
		io.WriteString(w, resString)
	}else{
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
	}
}

func PostNiceHandler(w http.ResponseWriter, req *http.Request) {
	if req.Method == http.MethodPost {
		io.WriteString(w, "Posting Nice...\n")
	}else{
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
	}
}

func PostCommentHandler(w http.ResponseWriter, req *http.Request) {
	if req.Method == http.MethodPost {
		io.WriteString(w, "Posting Comment...\n")
	}else{
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
	}
}