package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Name        string `json:"name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	StudentName string `json:"studentName"`
	StudentCode string `json:"studentCode"`
	Password    string `json:"password"`
}

type LoginResponse struct {
	Message string `json:"message"`
	Token   string `json:"token"`
	Role    string `json:"role"`
	Name    string `json:"name"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type User struct {
	PasswordHash string
	Role         string
	Name         string
	Phone        string
	StudentName  string
	StudentCode  string
}

var users = map[string]User{}
var usersMutex sync.Mutex

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Archivo .env no encontrado")
	}

	createDefaultUsers()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	http.HandleFunc("/api/login", loginHandler)
	http.HandleFunc("/api/register", registerHandler)

	log.Println("Servidor AsisHuella corriendo en puerto:", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func createDefaultUsers() {
	adminHash, _ := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
	padreHash, _ := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)

	users["admin@asishuella.com"] = User{
		PasswordHash: string(adminHash),
		Role:         "Administrador",
		Name:         "Administrador General",
	}

	users["padre@asishuella.com"] = User{
		PasswordHash: string(padreHash),
		Role:         "Padre de Familia",
		Name:         "Padre de Familia",
		Phone:        "0999999999",
		StudentName:  "Estudiante de prueba",
		StudentCode:  "EST-001",
	}
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	enableCors(&w)

	if r.Method == http.MethodOptions {
		return
	}

	if r.Method != http.MethodPost {
		sendJSON(w, http.StatusMethodNotAllowed, ErrorResponse{
			Error: "Método no permitido",
		})
		return
	}

	var request LoginRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		sendJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "Datos inválidos",
		})
		return
	}

	email := strings.ToLower(strings.TrimSpace(request.Email))

	usersMutex.Lock()
	user, exists := users[email]
	usersMutex.Unlock()

	if !exists {
		sendJSON(w, http.StatusUnauthorized, ErrorResponse{
			Error: "Correo o contraseña incorrectos",
		})
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(request.Password))
	if err != nil {
		sendJSON(w, http.StatusUnauthorized, ErrorResponse{
			Error: "Correo o contraseña incorrectos",
		})
		return
	}

	token, err := generateJWT(email, user.Role, user.Name)
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "Error al generar token",
		})
		return
	}

	sendJSON(w, http.StatusOK, LoginResponse{
		Message: "Inicio de sesión exitoso",
		Token:   token,
		Role:    user.Role,
		Name:    user.Name,
	})
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	enableCors(&w)

	if r.Method == http.MethodOptions {
		return
	}

	if r.Method != http.MethodPost {
		sendJSON(w, http.StatusMethodNotAllowed, ErrorResponse{
			Error: "Método no permitido",
		})
		return
	}

	var request RegisterRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		sendJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "Datos inválidos",
		})
		return
	}

	request.Name = strings.TrimSpace(request.Name)
	request.Email = strings.ToLower(strings.TrimSpace(request.Email))
	request.Phone = strings.TrimSpace(request.Phone)
	request.StudentName = strings.TrimSpace(request.StudentName)
	request.StudentCode = strings.TrimSpace(request.StudentCode)

	if request.Name == "" || request.Email == "" || request.Phone == "" || request.StudentName == "" || request.StudentCode == "" || request.Password == "" {
		sendJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "Todos los campos son obligatorios",
		})
		return
	}

	if len(request.Password) < 6 {
		sendJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "La contraseña debe tener mínimo 6 caracteres",
		})
		return
	}

	usersMutex.Lock()
	_, exists := users[request.Email]

	if exists {
		usersMutex.Unlock()
		sendJSON(w, http.StatusConflict, ErrorResponse{
			Error: "El correo ya está registrado",
		})
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		usersMutex.Unlock()
		sendJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "Error al proteger la contraseña",
		})
		return
	}

	users[request.Email] = User{
		PasswordHash: string(passwordHash),
		Role:         "Padre de Familia",
		Name:         request.Name,
		Phone:        request.Phone,
		StudentName:  request.StudentName,
		StudentCode:  request.StudentCode,
	}

	usersMutex.Unlock()

	sendJSON(w, http.StatusCreated, map[string]string{
		"message": "Padre de familia registrado correctamente",
		"role":    "Padre de Familia",
	})
}

func generateJWT(email string, role string, name string) (string, error) {
	secret := os.Getenv("JWT_SECRET")

	claims := jwt.MapClaims{
		"email": email,
		"role":  role,
		"name":  name,
		"exp":   time.Now().Add(time.Hour * 2).Unix(),
		"iat":   time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(secret))
}

func sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func enableCors(w *http.ResponseWriter) {
	(*w).Header().Set("Access-Control-Allow-Origin", "*")
	(*w).Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	(*w).Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
}