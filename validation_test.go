package golang_validation

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
)

func TestValidation(t *testing.T) {
	var validate *validator.Validate = validator.New()
	if validate == nil {
		t.Error("validate error")
	}
}

// validation variable
func TestValidationVariable(t *testing.T) {
	validate := validator.New()
	user := "eko"
	err := validate.Var(user, "required")
	if err != nil {
		fmt.Println("error", err)
	}
}
func TestValidationTwoVariable(t *testing.T) {
	validate := validator.New()
	password := "password"
	confirmPassword := "password"
	err := validate.VarWithValue(password, confirmPassword, "eqfield")
	if err != nil {
		fmt.Println("error", err)
	}
}
func TestMultipleTag(t *testing.T) {
	validate := validator.New()
	user := "eko"
	err := validate.Var(user, "required,numeric")
	if err != nil {
		fmt.Println(err)
	}
}
func TestTagParameter(t *testing.T) {
	validate := validator.New()
	user := "9999999"
	err := validate.Var(user, "required,numeric,min=5,max=10")
	if err != nil {
		fmt.Print(err)
	}
}

func TestStruct(t *testing.T) {
	type LoginRequest struct {
		Username string `validate:"email,required"`
		Password string `validate:"required,min=5"`
	}
	validate := validator.New()
	loginRequest := LoginRequest{
		Username: "eko@gmail.com",
		Password: "password",
	}
	err := validate.Struct(loginRequest)
	if err != nil {
		fmt.Println(err.Error())
	}
}
func TestValidationError(t *testing.T) {
	type LoginRequest struct {
		Username string `validate:"email,required"`
		Password string `validate:"required,min=5"`
	}
	validate := validator.New()
	loginRequest := LoginRequest{
		Username: "eko@",
		Password: "eko",
	}
	err := validate.Struct(loginRequest)
	if err != nil {
		validationErrors := err.(validator.ValidationErrors)
		for _, fieldError := range validationErrors {
			fmt.Println("error", fieldError.Field(), "on tag", fieldError.Tag(), " with error ", fieldError.Error())
		}
	}
}
func TestCrossField(t *testing.T) {
	type RegisterRequest struct {
		Username        string `validate:"required,email"`
		Password        string `validate:"required,min=5"`
		ConfirmPassword string `validate:"required,eqfield"`
	}
	registerRequest := RegisterRequest{
		Username:        "win@gmail.com",
		Password:        "password",
		ConfirmPassword: "passworde",
	}
	validate := validator.New()
	err := validate.Struct(registerRequest)
	if err != nil {
		fmt.Println(err.Error())
	}
}
func TestNestedStructValidation(t *testing.T) {
	type Address struct {
		City    string `validate:"required"`
		Country string `validate:"required"`
	}
	type User struct {
		ID      string  `validate:"required"`
		Name    string  `validate:"required"`
		Address Address `validate:"required"`
	}
	validate := validator.New()
	userRequest := User{
		ID:   "",
		Name: "",
		Address: Address{
			City:    "",
			Country: "",
		},
	}
	err := validate.Struct(userRequest)
	if err != nil {
		fmt.Println(err.Error())
	}
}

// validation collection
func TestValidationCollection(t *testing.T) {
	type Address struct {
		City    string `validate:"required"`
		Country string `validate:"required"`
	}
	type User struct {
		Name      string    `validate:"required"`
		ID        string    `validate:"required"`
		Addresses []Address `validate:"required,dive"`
	}
	validate := validator.New()
	userRequest := User{
		Name: "",
		ID:   "",
		Addresses: []Address{
			{
				City:    "",
				Country: "",
			},
			{
				City:    "",
				Country: "",
			},
		},
	}
	err := validate.Struct(userRequest)
	if err != nil {
		fmt.Println(err.Error())
	}
}
func TestBasicCollection(t *testing.T) {
	type Address struct {
		Country string `validate:"required"`
		City    string `validate:"required"`
	}
	type User struct {
		ID        string    `validate:"required"`
		Name      string    `validate:"required"`
		Addresses []Address `validate:"required,dive"`
		Hobbies   []string  `validate:"required,dive,required,min=3"`
	}
	userRequest := User{
		ID:      "",
		Name:    "",
		Hobbies: []string{"gaming", "ok", "coding"},
		Addresses: []Address{
			{
				Country: "",
				City:    "",
			},
			{
				Country: "",
				City:    "",
			},
		},
	}
	validate := validator.New()
	err := validate.Struct(userRequest)
	if err != nil {
		fmt.Println(err.Error())
	}
}
func TestValidationMap(t *testing.T) {
	type Address struct {
		Country string `validate:"required"`
		City    string `validate:"required"`
	}
	type School struct {
		Name string `validate:"required"`
	}
	type User struct {
		ID        string            `validate:"required"`
		Name      string            `validate:"required"`
		Addresses []Address         `validate:"required,dive"`
		Hobbies   []string          `validate:"required,dive,required,min=3"`
		Schools   map[string]School `validate:"dive,keys,required,min=2,endkeys"`
	}

	loginRequest := User{
		ID:   "",
		Name: "",
		Addresses: []Address{
			{
				Country: "",
				City:    "",
			},
		},
		Hobbies: []string{"Gaming"},
		Schools: map[string]School{
			"SD": {
				Name: "SD 001",
			},
			"SMP": {
				Name: "",
			},
			"": {
				Name: "",
			},
		},
	}
	validate := validator.New()
	err := validate.Struct(loginRequest)
	if err != nil {
		fmt.Println("error", err)
	}
}
func TestBasicMap(t *testing.T) {
	type Address struct {
		Country string `validate:"required"`
		City    string `validate:"required"`
	}
	type School struct {
		Name string `validate:"required"`
	}
	type User struct {
		ID        string            `validate:"required"`
		Name      string            `validate:"required"`
		Addresses []Address         `validate:"required,dive"`
		Hobbies   []string          `validate:"required,dive,required,min=3"`
		Schools   map[string]School `validate:"dive,keys,required,min=2,endkeys"`
		Wallet    map[string]int    `validate:"dive,keys,required,endkeys,required,gt=0"`
	}

	loginRequest := User{
		ID:   "",
		Name: "",
		Addresses: []Address{
			{
				Country: "",
				City:    "",
			},
		},
		Hobbies: []string{"Gaming"},
		Schools: map[string]School{
			"SD": {
				Name: "SD 001",
			},
			"SMP": {
				Name: "",
			},
			"": {
				Name: "",
			},
		},
		Wallet: map[string]int{
			"BCA":     20000,
			"MANDIRI": 0,
			"":        40000,
		},
	}
	validate := validator.New()
	err := validate.Struct(loginRequest)
	if err != nil {
		fmt.Println("error", err)
	}
}

func TestAliasTag(t *testing.T) {
	validate := validator.New()
	validate.RegisterAlias("varchar", "required,max=255")
	type Saller struct {
		ID     string `validate:"varchar,min=5"`
		Name   string `validate:"varchar"`
		Owner  string `validate:"varchar"`
		Slogan string `validate:"varchar"`
	}
	sallerRequest := Saller{
		ID:     "123",
		Name:   "",
		Owner:  "",
		Slogan: "",
	}
	err := validate.Struct(sallerRequest)
	if err != nil {
		fmt.Println("error", err.Error())
	}
}
func MustValidUsername(field validator.FieldLevel) bool {
	value, ok := field.Field().Interface().(string)
	if ok {
		if value != strings.ToUpper(value) {
			return false
		}
		if len(value) < 5 {
			return false
		}
	}
	return true
}

func TestCustomValidation(t *testing.T) {
	validate := validator.New()
	validate.RegisterValidation("username", MustValidUsername)
	type LoginRequest struct {
		Username string `validate:"required,username"`
		Password string `validate:"required"`
	}
	request := LoginRequest{
		Username: "username",
		Password: "",
	}
	err := validate.Struct(request)
	if err != nil {
		fmt.Println("error", err.Error())
	}
}

var regexNumber = regexp.MustCompile("^[0-9]+$")

func MustValidPin(field validator.FieldLevel) bool {
	length, err := strconv.Atoi(field.Param())
	if err != nil {
		panic(err)
	}
	value := field.Field().String()
	if !regexNumber.MatchString(value) {
		return false
	}
	return len(value) == length
}
func TestCustomValidationParams(t *testing.T) {
	validate := validator.New()
	validate.RegisterValidation("pin", MustValidPin)
	type LoginRequest struct {
		Phone string `validate:"required"`
		Pin   string `validate:"required,pin=2"`
	}
	request := LoginRequest{
		Phone: "081477084167",
		Pin:   "12",
	}
	err := validate.Struct(request)
	if err != nil {
		fmt.Println("error", err)
	}
}

// or rules

func TestOrRules(t *testing.T) {
	type Login struct {
		Username string `validate:"required,email|numeric"`
		Password string `validate:"required"`
	}
	login := Login{
		Username: "email@gmail.com",
		Password: "password",
	}
	validate := validator.New()
	err := validate.Struct(login)
	if err != nil {
		fmt.Println("error", err.Error())
	}
}

// custom cross field
func MustEqualsIgnoreField(field validator.FieldLevel) bool {
	value, _, _, ok := field.GetStructFieldOK2()
	//1 .value 2. data type 3.boolean nullable or not 4.ok or not
	if !ok {
		panic("FIELD NOT OK")
	}
	firstValue := strings.ToUpper(field.Field().String())
	secondValue := strings.ToUpper(value.String())
	return firstValue == secondValue
}
func TestCustomCrossField(t *testing.T) {
	validate := validator.New()
	validate.RegisterValidation("field_equals_ignore_field", MustEqualsIgnoreField)
	type User struct {
		Username string `validate:"required,field_equals_ignore_field=Email|field_equals_ignore_field=Phone"`
		Email    string `validate:"required,email"`
		Phone    string `validate:"required,numeric"`
		Name     string `validate:"required"`
	}
	user := User{
		Username: "081",
		Email:    "eko@example.com",
		Phone:    "081",
		Name:     "eki",
	}
	err := validate.Struct(user)
	if err != nil {
		fmt.Println("error this reseponse", err)
	}
}

// struct level validation
type RegisterRequest struct {
	Username string `validate:"required"`
	Email    string `validate:"required,email"`
	Phone    string `validate:"required,numeric"`
	Password string `validate:"required"`
}

func MustValidRegistrationSuccess(level validator.StructLevel) {
	request := level.Current().Interface().(RegisterRequest)
	if request.Username == request.Phone || request.Username == request.Email {
		// success function
	} else {
		level.ReportError(request.Username, "Username", "Username", "Username", "")
	}
}
func TestStructLevelValidation(t *testing.T) {
	validate := validator.New()
	validate.RegisterStructValidation(MustValidRegistrationSuccess, RegisterRequest{})

	request := RegisterRequest{
		Username: "081",
		Email:    "win@example.com",
		Phone:    "081",
		Password: "password",
	}
	err := validate.Struct(request)
	if err != nil {
		fmt.Println("error", err.Error())
	}
}
