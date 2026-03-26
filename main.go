package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func chatbotResponse(input string) string {
	input = strings.ToLower(input)

	if strings.Contains(input, "hello") {
		return "Hi there! 😄"
	} else if strings.Contains(input, "how are you") {
		return "I'm just a bot, but I'm feeling great! 🤖"
	} else if strings.Contains(input, "name") {
		return "I'm MockGoBot 💻"
	} else if strings.Contains(input, "bye") {
		return "Goodbye! Have a nice day 👋"
	} else if strings.Contains(input, "joke") {
		return "Why did the programmer quit his job? Because he didn't get arrays! 😆"
	} else if strings.Contains(input, "i want to know what you can do") {
		return "I can help answer any sort of questions, give advice or just have a chat with you 😊"
	} else {
		return "Sorry, I don't understand that. Can you try something else?"
	}
}

func chatHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		return
	}

	var req struct {
		Message string `json:"message"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	reply := chatbotResponse(req.Message)

	json.NewEncoder(w).Encode(map[string]string{"reply": reply})
}

func main() {
	http.HandleFunc("/chat", chatHandler)
	fmt.Println("MockGoBot server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
