# ASCII ART WEB STYLIZE

## Description
Ascii-Art-Web-Stylize is a web application that allows users to create and display ASCII art with different banners (shadow, standard, thinkertoy).

## Usage 
1. Clone the repository:
   ```bash
   git clone ascii-art-web-stylize.git
   cd ascii-art-web-stylize
   ```

2. Run the server:
   ```bash
   make
   ```
   or 
   ```bash
   go run .
   ```

3. Open your browser at:
   ```
   http://localhost:8080
   ```

4. Type your text, pick a banner style (`standard`, `shadow`, `thinkertoy`), and click **Generate**.

## Features
- Users can enter text
- Users can select a banner type (shadow, standard, thinkertoy). Default banner is standard
- Users can generate ASCII art based on their inputs.

## HTTP Endpoints
- GET / : Sends an HTML response, the main page
- POST /ascii-art : Accepts data for generating ASCCI art

## HTTP Status Codes
- 200 OK
- 400 Bad Request
- 404 Not Found
- 500 Internal Server Error

## Project's Structure
```bash
ascii-art-stylise/
|____Makefile
|____errs
| |____errors.go
|____README.md
|____asciiart
| |____getGraphicRepresentation.go
| |____printGraphicRepresentation.go
| |____asciiart_test.go
|____server
| |____server.go
| |____server_test.go
|____handlers
| |____generateAscii.go
| |____home.go
| |____handlers_test.go
|____main.go
|____templates
| |____home.html
|____banners
| |____shadow.txt
| |____standard.txt
| |____thinkertoy.txt
|____LICENSE
|____static
| |____styles.css
|____routes
| |____routes_test.go
| |____routes.go
|____go.mod
```