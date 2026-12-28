package server

import "github.com/labstack/echo/v5"

const swaggerIndexHTML = `<!doctype html>
<html lang="es">
  <head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>AlquilerPeru API</title>
    <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
  </head>
  <body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
    <script>
      window.onload = () => {
        window.ui = SwaggerUIBundle({
          url: '/swagger/doc.json',
          dom_id: '#swagger-ui',
          presets: [SwaggerUIBundle.presets.apis],
        });
      };
    </script>
  </body>
</html>`

func swaggerUI(c *echo.Context) error {
	path := c.Param("*")
	switch path {
	case "", "index.html":
		return c.HTML(200, swaggerIndexHTML)
	case "doc.json":
		return c.File("docs/swagger.json")
	case "swagger.json":
		return c.File("docs/swagger.json")
	case "swagger.yaml":
		return c.File("docs/swagger.yaml")
	default:
		return echo.ErrNotFound
	}
}
