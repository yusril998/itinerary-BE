package response

import "github.com/gofiber/fiber/v2"

type Meta struct {
	Code    int      `json:"code"`
	Status  string   `json:"status"`
	Message string   `json:"message"`
	Errors  []string `json:"errors"`
}

type Response struct {
	Meta Meta        `json:"meta"`
	Data interface{} `json:"data"`
}

type Pager struct {
	FirstPageUrl string `json:"first_page_url"`
	LastPageUrl  string `json:"last_page_url"`
	NextPageUrl  string `json:"next_page_url"`
	PrevPageUrl  string `json:"prev_page_url"`
	TotalAllData int    `json:"total_all_data"`
}
type PaginationResponse struct {
	Meta
	Data  interface{} `json:"data"`
	Pager Pager
}

func Success(c *fiber.Ctx, code int, data interface{}, message string) error {
	if message == "" {
		message = "Data processed successfully"
	}

	return c.Status(fiber.StatusOK).JSON(Response{
		Meta: Meta{
			Code:    code,
			Status:  "success",
			Message: message,
			Errors:  make([]string, 0),
		},
		Data: data,
	})
}

func Error(c *fiber.Ctx, code int, message string, err []string) error {
	if message == "" {
		message = "An error occurred"
	}

	return c.Status(code).JSON(Response{
		Meta: Meta{
			Code:    code,
			Status:  "error",
			Message: message,
			Errors:  err,
		},
		Data: nil,
	})
}

func Pagination(c *fiber.Ctx, pager Pager, data interface{}, message string) error {
	if message == "" {
		message = "Data received successfully"
	}

	return c.Status(fiber.StatusOK).JSON(PaginationResponse{
		Meta: Meta{
			Code:    fiber.StatusOK,
			Status:  "success",
			Message: message,
			Errors:  make([]string, 0),
		},
		Data:  data,
		Pager: pager,
	})
}

func FormatPagination(data Pager) Pager {
	return Pager{
		FirstPageUrl: data.FirstPageUrl,
		LastPageUrl:  data.LastPageUrl,
		NextPageUrl:  data.NextPageUrl,
		PrevPageUrl:  data.PrevPageUrl,
		TotalAllData: data.TotalAllData,
	}
}
