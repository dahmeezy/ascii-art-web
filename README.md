# ASCII Art Web

A web-based ASCII art generator built with Go. It allows users to enter text, choose a banner style, and generate ASCII art directly in their browser.

## Overview

ASCII Art Web extends the ASCII art generation functionality into a browser-based application. Instead of generating output only through a command-line interface, users can interact with a simple web interface to create and display ASCII art.

## Features

- **Multiple banner styles:** Choose between Standard, Shadow and Thinkertoy.
- **Text input:** Enter the text you want to convert.
- **ASCII art generation:** Convert supported characters into graphical text.
- **Web interface:** Generate and display results directly in the browser.
- **Input validation:** Reject empty input, unsupported characters and invalid banner selections.
- **Error handling:** Handle missing banner files and template errors.

## Technologies Used

- Go
- HTML
- CSS
- Go standard library (`net/http`, `html/template`)

## Project Structure

```text
ascii-art-web/
└── ascii/
    ├── ascii.go
    ├── handlers.go
    ├── main.go
    ├── go.mod
    ├── banners/
    │   ├── standard.txt
    │   ├── shadow.txt
    │   └── thinkertoy.txt
    ├── static/
    │   ├── ascii.css
    │   ├── welcome.css
    │   └── image.png
    └── template/
        ├── index.html
        └── landingpage.html
```

## Getting Started

### Requirements

- Go 1.22.2 or later

### Installation

Clone the repository:

```bash
git clone https://github.com/dahmeezy/ascii-art-web.git
```

Navigate into the application directory:

```bash
cd ascii-art-web/ascii
```

### Run the Application

Start the web server:

```bash
go run .
```

By default, the application runs on port `8080`.

Open your browser and visit:

```text
http://localhost:8080
```

The application also supports a custom port through the `PORT` environment variable.

## How to Use

1. Open the application in your browser.
2. Select the option to make ASCII art.
3. Enter the text you want to convert.
4. Choose a banner style: Standard, Shadow or Thinkertoy.
5. Generate your ASCII art and view the result.

## HTTP Routes

| Method | Route | Description |
|---|---|---|
| GET | `/` | Displays the landing page. |
| GET | `/makeascii` | Displays the ASCII generator form. |
| POST | `/asciiart` | Processes the submitted text and generates ASCII art. |

## Error Handling

The application handles several error conditions:

- `400 Bad Request`: Empty input, unsupported characters, invalid banner selection or an unsupported request method.
- `404 Not Found`: Requested banner file is unavailable.
- `500 Internal Server Error`: Template loading fails.

## What I Learned

Building this project provided practical experience with:

- Creating a web server using Go.
- Handling HTTP requests and form submissions.
- Working with HTML templates.
- Serving static files such as CSS.
- Processing text and reading banner files.
- Connecting a browser interface to backend functionality.

## Author

**Zainab Yusuf**

[GitHub](https://github.com/dahmeezy)
