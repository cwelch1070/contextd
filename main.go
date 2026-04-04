package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

// Ollama Request Structure
type RequestBody struct {
	Model    string           `json:"model"`
	Messages []MessageDetails `json:"messages"`
}

type MessageDetails struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func handler(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		msg := fmt.Sprintf("Failed to read request body: %s", err.Error())
		http.Error(w, msg, http.StatusBadRequest)
		return
	}

	var chatRequest RequestBody
	err = json.Unmarshal(body, &chatRequest)
	if err != nil {
		http.Error(w, "Invalid json", http.StatusBadRequest)
		return
	}

	souldPrompt, err := os.ReadFile(os.Getenv("SOUL_PROMPT"))
	if err != nil {
		msg := fmt.Sprintf("Failed to read soul.md: %s", err.Error())
		http.Error(w, msg, http.StatusInternalServerError)
	}

	behaviorPrompt, err := os.ReadFile(os.Getenv("BEHAVIOR_PROMPT"))
	if err != nil {
		msg := fmt.Sprintf("Failed to read bahavior.md: %s", err.Error())
		http.Error(w, msg, http.StatusInternalServerError)
	}

	relationshipPrompt, err := os.ReadFile(os.Getenv("RELATIONSHIP_PROMPT"))
	if err != nil {
		msg := fmt.Sprintf("Failed to read relationship.md: %s", err.Error())
		http.Error(w, msg, http.StatusInternalServerError)
	}

	prompt := string(souldPrompt) + string(behaviorPrompt) + string(relationshipPrompt)

	chatRequest.Messages = append([]MessageDetails{
		{
			Role:    "system",
			Content: prompt,
		},
	}, chatRequest.Messages...)

	modifiedChatRequest, err := json.Marshal(chatRequest)
	if err != nil {
		msg := fmt.Sprintf("Error seralizing payload to json after modification: %s", err.Error())
		http.Error(w, msg, http.StatusInternalServerError)
		return
	}

	request, err := http.NewRequest(
		http.MethodPost,
		os.Getenv("OLLAMA_BASE_URL"),
		bytes.NewReader(modifiedChatRequest),
	)
	if err != nil {
		msg := fmt.Sprintf("An error occured building the request: %s", err.Error())
		http.Error(w, msg, http.StatusInternalServerError)
		return
	}

	request.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	response, err := client.Do(request)
	if err != nil {
		msg := fmt.Sprintf("An Error occured sending request to Ollama server: %s", err.Error())
		http.Error(w, msg, http.StatusInternalServerError)
		return
	}
	defer response.Body.Close()

	w.WriteHeader(response.StatusCode)
	io.Copy(w, response.Body)
}

func main() {
	http.HandleFunc("/api/chat", handler)
	fmt.Println("Started")
	log.Fatal(http.ListenAndServe(os.Getenv("PORT"), nil))
}
