package main

import (
	"errors"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.POST("/register", func(ctx *gin.Context) {
		body := Body{}

		if err := ctx.ShouldBind(&body); err != nil{
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}
		if err := ValidateBody(body); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}
		ctx.JSON(http.StatusOK, gin.H{
			"message": "akun berhasil didaftarkan",
			"body": body,
		})
	})

	router.POST("/login", func(ctx *gin.Context) {
		body := Body{}

		if err := ctx.ShouldBind(&body); err != nil{
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
				"succes": false,
			})
			return
		}
		if err := ValidateBody(body); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}
		ctx.JSON(http.StatusOK, gin.H{
			"message": "Login berhasil",
			"body": body,
		})
	})

	router.NoRoute(func(ctx *gin.Context) {
		ctx.JSON(http.StatusNotFound, Status{Message: "Halaman tidak ditemukan", Status: 404})
	})

	router.Run("localhost:5000")
}

type Status struct {
	Message string
	Status  int
}


type Body struct {
	Email    string `form:"email" json:"email" binding:"required"`
	Password string `form:"password" json:"password" binding:"required"`
}

func ValidateBody(body Body) error {
	re, err := regexp.Compile("^[a-zA-Z0-9._%+]+@[a-zA-Z0-9.]+[A-Za-z]{2,}$")
	if err != nil {
		return err
	}
	if isMatch := re.Match([]byte(body.Email)); !isMatch{
		return errors.New("format email tidak sesuai")
	}
	rg, er := regexp.Compile("^[A-Za-z0-9!@#$%^&*()_+]{8,}$")
	if er != nil {
		return er
	}
	if pwdIsMatch := rg.Match([]byte(body.Password)); !pwdIsMatch{
		return errors.New("password harus terdiri dari 1 huruf besar, 1 huruf kecil, karakter spesial !@#$%^&*()_+ dan panjang karakter minimal 8")
	}
	return nil
}
