package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/TechBowl-japan/go-stations/model"
)

type HealthzHandler struct{}

func (h *HealthzHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// HealthzResponseを作成し、Messageに"OK"を設定
	response := model.HealthzResponse{
		Message: "OK",
	}

	// JSONエンコーダーを作成し、レスポンスを書き込む
	encoder := json.NewEncoder(w)
	if err := encoder.Encode(response); err != nil {
		// エラーが発生した場合はログに出力
		log.Println(err)
	}
}
