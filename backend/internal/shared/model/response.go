package model

import "github.com/gofiber/fiber/v2"

type InvalidParam struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

// ProblemDetails implements RFC 7807 Problem Details for HTTP APIs.
type ProblemDetails struct {
	Type          string         `json:"type,omitempty"`
	Title         string         `json:"title"`
	Status        int            `json:"status"`
	Detail        string         `json:"detail,omitempty"`
	Code          string         `json:"code,omitempty"`
	InvalidParams []InvalidParam `json:"invalid_params,omitempty"`
}

func SendProblem(c *fiber.Ctx, problem ProblemDetails) error {
	c.Set(fiber.HeaderContentType, "application/problem+json")
	return c.Status(problem.Status).JSON(problem)
}
