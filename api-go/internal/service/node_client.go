package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"coding-challenge/api-go/internal/model"
)

func SendToNode(q [][]float64, r [][]float64) (*model.StatisticsResponse, error) {
	request := model.StatisticsRequest{
		Matrices: [][][]float64{
			q,
			r,
		},
	}

	body, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	nodeURL := os.Getenv("NODE_API_URL")

	if nodeURL == "" {
		nodeURL = "http://localhost:3001"
	}

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	response, err := client.Post(
		nodeURL+"/statistics",
		"application/json",
		bytes.NewBuffer(body),
	)

	if err != nil {
		return nil, fmt.Errorf("error comunicando con Node.js: %w", err)
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"Node.js respondió con código %d",
			response.StatusCode,
		)
	}

	var statistics model.StatisticsResponse

	if err := json.NewDecoder(response.Body).Decode(&statistics); err != nil {
		return nil, fmt.Errorf("error leyendo respuesta de Node.js: %w", err)
	}

	return &statistics, nil
}