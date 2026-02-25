package main

import (
	"log"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	ID        uint      `gorm:"primarykey"`
	Email     string    `gorm:"unique;not null"`
	Phone     string    `gorm:"unique"`
	Password  string    `gorm:"not null"`
	CallSign  string    `gorm:"column:call_sign"`
	Rank      string    `gorm:"default:Recruit"`
	CreatedAt time.Time
}

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type AuthResponse struct {
	Success bool              `json:"success"`
	Message string            `json:"message"`
	Errors  []ValidationError `json:"errors,omitempty"`
}

var db *gorm.DB

func main() {
	var err error
	db, err = gorm.Open(sqlite.Open("tactical_auth.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	db.AutoMigrate(&User{})
	seedDefaultUser()

	engine := html.New("./templates", ".html")
	app := fiber.New(fiber.Config{
		Views: engine,
	})

	app.Get("/", func(c *fiber.Ctx) error {
		return c.Redirect("/login")
	})

	app.Get("/login", func(c *fiber.Ctx) error {
		return c.Render("login", fiber.Map{})
	})

	app.Get("/register", func(c *fiber.Ctx) error {
		return c.Render("register", fiber.Map{})
	})

	app.Get("/dashboard", func(c *fiber.Ctx) error {
		return c.Render("dashboard", fiber.Map{})
	})

	app.Post("/api/login", handleLogin)
	app.Post("/api/register", handleRegister)
	app.Post("/api/validate-field", handleFieldValidation)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("🎖️ Tactical Command HQ running on port %s", port)
	log.Fatal(app.Listen(":" + port))
}

func seedDefaultUser() {
	var count int64
	db.Model(&User{}).Where("phone = ?", "+1 (555) 234-5678").Count(&count)
	if count == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("commander123"), bcrypt.DefaultCost)
		defaultUser := User{
			Email:    "commander@tactical.mil",
			Phone:    "+1 (555) 234-5678",
			Password: string(hashedPassword),
			CallSign: "ALPHA-ONE",
			Rank:     "Commander",
		}
		db.Create(&defaultUser)
		log.Println("🎖️ Default commander created: commander@tactical.mil / commander123")
	}
}

func handleLogin(c *fiber.Ctx) error {
	type LoginRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(AuthResponse{Success: false, Message: "Invalid request format"})
	}

	var errors []ValidationError

	req.Email = strings.TrimSpace(req.Email)
	req.Password = strings.TrimSpace(req.Password)

	if req.Email == "" {
		errors = append(errors, ValidationError{Field: "email", Message: "Email coordinates required"})
	}
	if req.Password == "" {
		errors = append(errors, ValidationError{Field: "password", Message: "Access code required"})
	}

	if len(errors) > 0 {
		return c.JSON(AuthResponse{Success: false, Message: "Validation failed", Errors: errors})
	}

	var user User
	result := db.Where("email = ?", req.Email).First(&user)
	if result.Error != nil {
		return c.JSON(AuthResponse{
			Success: false,
			Message: "Access denied",
			Errors:  []ValidationError{{Field: "email", Message: "Operative not found in database"}},
		})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return c.JSON(AuthResponse{
			Success: false,
			Message: "Access denied",
			Errors:  []ValidationError{{Field: "password", Message: "Invalid access code"}},
		})
	}

	return c.JSON(AuthResponse{Success: true, Message: "Access granted, Commander"})
}

func handleRegister(c *fiber.Ctx) error {
	type RegisterRequest struct {
		Email    string `json:"email"`
		CallSign string `json:"callsign"`
		Password string `json:"password"`
		Confirm  string `json:"confirm"`
	}

	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(AuthResponse{Success: false, Message: "Invalid request format"})
	}

	var errors []ValidationError

	req.Email = strings.TrimSpace(req.Email)
	req.CallSign = strings.TrimSpace(req.CallSign)
	req.Password = strings.TrimSpace(req.Password)
	req.Confirm = strings.TrimSpace(req.Confirm)

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	if req.Email == "" {
		errors = append(errors, ValidationError{Field: "email", Message: "Email coordinates required"})
	} else if !emailRegex.MatchString(req.Email) {
		errors = append(errors, ValidationError{Field: "email", Message: "Invalid email format"})
	} else {
		var existing User
		if db.Where("email = ?", req.Email).First(&existing).Error == nil {
			errors = append(errors, ValidationError{Field: "email", Message: "Operative already registered"})
		}
	}

	callsignRegex := regexp.MustCompile(`^[A-Z0-9\-]{3,15}$`)
	if req.CallSign == "" {
		errors = append(errors, ValidationError{Field: "callsign", Message: "Call sign required"})
	} else if !callsignRegex.MatchString(strings.ToUpper(req.CallSign)) {
		errors = append(errors, ValidationError{Field: "callsign", Message: "3-15 chars: A-Z, 0-9, hyphen only"})
	}

	if req.Password == "" {
		errors = append(errors, ValidationError{Field: "password", Message: "Access code required"})
	} else if len(req.Password) < 8 {
		errors = append(errors, ValidationError{Field: "password", Message: "Minimum 8 characters required"})
	} else {
		hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(req.Password)
		hasLower := regexp.MustCompile(`[a-z]`).MatchString(req.Password)
		hasNumber := regexp.MustCompile(`[0-9]`).MatchString(req.Password)
		if !hasUpper || !hasLower || !hasNumber {
			errors = append(errors, ValidationError{Field: "password", Message: "Must contain uppercase, lowercase, and number"})
		}
	}

	if req.Confirm == "" {
		errors = append(errors, ValidationError{Field: "confirm", Message: "Confirmation required"})
	} else if req.Password != req.Confirm {
		errors = append(errors, ValidationError{Field: "confirm", Message: "Access codes do not match"})
	}

	if len(errors) > 0 {
		return c.JSON(AuthResponse{Success: false, Message: "Enlistment failed", Errors: errors})
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	newUser := User{
		Email:    req.Email,
		CallSign: strings.ToUpper(req.CallSign),
		Password: string(hashedPassword),
		Rank:     "Recruit",
	}

	if err := db.Create(&newUser).Error; err != nil {
		return c.JSON(AuthResponse{Success: false, Message: "Database error during enlistment"})
	}

	return c.JSON(AuthResponse{Success: true, Message: "Enlistment complete! Welcome aboard, soldier"})
}

func handleFieldValidation(c *fiber.Ctx) error {
	type FieldRequest struct {
		Field string `json:"field"`
		Value string `json:"value"`
	}

	var req FieldRequest
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(fiber.Map{"valid": false, "message": "Invalid request"})
	}

	value := strings.TrimSpace(req.Value)

	switch req.Field {
	case "email":
		if value == "" {
			return c.JSON(fiber.Map{"valid": false, "message": "Email coordinates required"})
		}
		emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
		if !emailRegex.MatchString(value) {
			return c.JSON(fiber.Map{"valid": false, "message": "Invalid transmission format"})
		}
		var existing User
		if db.Where("email = ?", value).First(&existing).Error == nil {
			return c.JSON(fiber.Map{"valid": false, "message": "Operative already in system"})
		}
		return c.JSON(fiber.Map{"valid": true, "message": "Coordinates confirmed"})

	case "callsign":
		if value == "" {
			return c.JSON(fiber.Map{"valid": false, "message": "Call sign required"})
		}
		callsignRegex := regexp.MustCompile(`^[A-Z0-9\-]{3,15}$`)
		if !callsignRegex.MatchString(strings.ToUpper(value)) {
			return c.JSON(fiber.Map{"valid": false, "message": "3-15 chars: A-Z, 0-9, hyphen"})
		}
		return c.JSON(fiber.Map{"valid": true, "message": "Call sign approved"})

	case "password":
		if value == "" {
			return c.JSON(fiber.Map{"valid": false, "message": "Access code required", "strength": 0})
		}
		strength := 0
		if len(value) >= 8 {
			strength++
		}
		if regexp.MustCompile(`[a-z]`).MatchString(value) {
			strength++
		}
		if regexp.MustCompile(`[A-Z]`).MatchString(value) {
			strength++
		}
		if regexp.MustCompile(`[0-9]`).MatchString(value) {
			strength++
		}
		if regexp.MustCompile(`[!@#$%^&*(),.?":{}|<>]`).MatchString(value) {
			strength++
		}

		if strength < 3 {
			return c.JSON(fiber.Map{"valid": false, "message": "Weak encryption level", "strength": strength})
		}
		ranks := []string{"", "Vulnerable", "Basic", "Secure", "Fortified", "Maximum Security"}
		return c.JSON(fiber.Map{"valid": true, "message": ranks[strength], "strength": strength})

	default:
		return c.JSON(fiber.Map{"valid": true, "message": ""})
	}
}
