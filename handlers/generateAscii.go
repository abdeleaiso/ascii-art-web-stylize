package handlers

import (
	"errors"
	"net/http"

	"ascii-art-web/asciiart"
	"ascii-art-web/errs"
)

type PageData struct {
    Output string
    Error  string
}

const maxDataSize int64 = 102400

func isValidBanner(banner string) bool {
	return banner == "shadow.txt" || banner == "standard.txt" || banner == "thinkertoy.txt"
}

func ParseFormInput(w http.ResponseWriter, r *http.Request) ([]string, []string, error) {
	// get data
	message, messageExist := r.PostForm["data"]
	banner, bannerExist := r.PostForm["font"]

	if !messageExist {
		return nil, nil, errs.ErrInvalidInput
	}

	if !bannerExist || len(banner) == 0 || !isValidBanner(banner[0]) {
		return nil, nil, errs.ErrInvalidBanner
	}
	return message, banner, nil
}

func maxInputSize(w http.ResponseWriter, r *http.Request, maxDataSize int64) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxDataSize)
	// parse form
	err := r.ParseForm()
	if err != nil {
		var maxBytesErr *http.MaxBytesError

		if errors.As(err, &maxBytesErr) {
			return errs.ErrRequestTooLarge
		}

		return errs.ErrInvalidRequest
	}
	return nil
}

func (h *templateHandler) GenerateAscii(w http.ResponseWriter, r *http.Request) {

	tmpl := h.templates.Lookup("home.html")
	if tmpl == nil {
		w.WriteHeader(http.StatusNotFound)
		tmpl.Execute(w, PageData{Error: "template not found"})
		return
	}

	err := maxInputSize(w, r, maxDataSize)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		tmpl.Execute(w, PageData{Error: "Bad request: "+err.Error()})
		return
	}

	message, banner, err := ParseFormInput(w, r)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		tmpl.Execute(w, PageData{Error: "Bad request: "+err.Error()})
		return
	}

	asciiart, err := asciiart.PrintGraphicRepresentation(message[0], "banners/"+banner[0])
	if err != nil {
		if errors.Is(err, errs.ErrInvalidInput) {
			w.WriteHeader(http.StatusBadRequest)
			tmpl.Execute(w, PageData{Error: "Bad request: "+err.Error()})
			return
		} else {
			w.WriteHeader(http.StatusInternalServerError)
			tmpl.Execute(w, PageData{Error: "Internal Server Error"})
			return
		}
	}

	err = tmpl.Execute(w, PageData{Output: asciiart})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		tmpl.Execute(w, PageData{Error: "Internal Server Error"})
		return
	}
}
