////////////////////////////////////////////////////////////////////////////
// Program: fiber_demo
// Purpose: Simplest fiber app demo
// Authors: Tong Sun (c) 2021-2027, All rights reserved
////////////////////////////////////////////////////////////////////////////

package main

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
)

////////////////////////////////////////////////////////////////////////////
// Constant and data type/structure definitions

const (
	aLiveStr    = ".-=#||#=-."             // 10B
	aLiveRepMin = 100 * 1000 * 2           // 10B*100=1k, * 1000 * 2 = 2m
	aLiveRepMax = aLiveRepMin + 100*24*2*2 // 1k*(1024+/-24)*2
)

////////////////////////////////////////////////////////////////////////////
// Global variables definitions

////////////////////////////////////////////////////////////////////////////
// Function definitions

// Function main
func init() {
	//Check ENV variables.
	envChecks()
}

func main() {
	app := fiber.New()

	// https://docs.gofiber.io/api/middleware/recover/
	// using default config
	//app.Use(recover.New())
	app.Use(recover.New(recover.Config{EnableStackTrace: true}))

	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello, World 👋!")
	})

	app.Get("/crashit", func(c fiber.Ctx) error {
		var m map[string]int
		// use before allocate
		m["a"] = 1
		return c.SendString("Not reached!")
	})

	app.Get("/health", func(c fiber.Ctx) error {
		return c.Status(fiber.StatusAlreadyReported).SendString("healthy 👋!")
	})

	// == Basic Routing

	app.Get("/alive", func(c fiber.Ctx) error {
		rep := randInt(aLiveRepMin, aLiveRepMax)
		msg := strings.Repeat(aLiveStr, rep)
		return c.SendString(msg) // ~ 2M string payload
	})

	// GET /hi/john
	app.Get("/hi/:name", func(c fiber.Ctx) error {
		msg := fmt.Sprintf("Hello, %s 👋!", c.Params("name"))
		return c.SendString(msg) // => Hello john 👋!
	})

	// GET /hi/john/75
	app.Get("/hi/:name/:age", func(c fiber.Ctx) error {
		msg := fmt.Sprintf("👴 %s is %s years old", c.Params("name"), c.Params("age"))
		return c.SendString(msg) // => 👴 john is 75 years old
	})

	// GET /flights/LAX-SFO
	app.Get("/flights/:from-:to", func(c fiber.Ctx) error {
		msg := fmt.Sprintf("💸 From: %s, To: %s", c.Params("from"), c.Params("to"))
		return c.SendString(msg) // => 💸 From: LAX, To: SFO
	})

	// GET /api/register
	app.Get("/api/*", func(c fiber.Ctx) error {
		msg := fmt.Sprintf("✋ %s", c.Params("*"))
		return c.SendString(msg) // => ✋ register
	})

	log.Fatal(app.Listen(":" + os.Getenv("PORT")))
}

//==========================================================================
// support functions

func randInt(min int, max int) int {
	// #nosec Use of weak random number generator (instead of crypto/rand)
	return min + rand.Intn(max-min)
}

func envChecks() {
	port, portExist := os.LookupEnv("PORT")

	if !portExist || port == "" {
		log.Fatal("PORT must be set as env var and not empty")
	}
}
