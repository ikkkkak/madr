package v1

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/maison-adrar/maison-adrar-server/internal/integrations/media/cloudinary"
)

type UploadsHandler struct {
	CloudName string
	APIKey    string
	APISecret string
	Folder    string
}

type uploadSignatureRequest struct {
	Folder string `json:"folder"`
}

type uploadSignatureResponse struct {
	CloudName string `json:"cloud_name"`
	APIKey    string `json:"api_key"`
	Timestamp int64  `json:"timestamp"`
	Folder    string `json:"folder"`
	Signature string `json:"signature"`
	UploadURL string `json:"upload_url"`
}

// CreateSignature returns a short-lived Cloudinary upload signature.
// Frontends can use it to upload directly to Cloudinary:
//  POST https://api.cloudinary.com/v1_1/{cloud_name}/image/upload
//  with form fields: file, api_key, timestamp, signature, folder.
func (h *UploadsHandler) CreateSignature(w http.ResponseWriter, r *http.Request) {
	if h.CloudName == "" || h.APIKey == "" || h.APISecret == "" {
		Err(w, http.StatusInternalServerError, "cloudinary not configured")
		return
	}
	var req uploadSignatureRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	folder := h.Folder
	if req.Folder != "" {
		folder = req.Folder
	}
	timestamp := time.Now().Unix()
	params := map[string]string{
		"timestamp": fmt.Sprintf("%d", timestamp),
	}
	if folder != "" {
		params["folder"] = folder
	}
	sig := cloudinary.BuildSignature(params, h.APISecret)
	resp := uploadSignatureResponse{
		CloudName: h.CloudName,
		APIKey:    h.APIKey,
		Timestamp: timestamp,
		Folder:    folder,
		Signature: sig,
		UploadURL: "https://api.cloudinary.com/v1_1/" + h.CloudName + "/image/upload",
	}
	JSON(w, http.StatusOK, resp)
}

