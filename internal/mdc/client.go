package mdc

import (
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const searchURL = "https://findclasses.mdc.edu/psc/PMYM1J/CUSTOMER/SA/c/COMMUNITY_ACCESS.CLASS_SEARCH.GBL"

type Client struct {
	http *http.Client
}

func New() (*Client, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	return &Client{http: &http.Client{Jar: jar, Timeout: 20 * time.Second}}, nil
}

func (c *Client) Open() (*goquery.Document, error) {
	res, err := c.http.Get(searchURL)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("class search: %s", res.Status)
	}
	return goquery.NewDocumentFromReader(res.Body)
}

func (c *Client) submit(doc *goquery.Document, action string, set map[string]string) (*goquery.Document, error) {
	form := url.Values{}
	doc.Find("input[type=hidden], input[type=text], select").Each(func(_ int, s *goquery.Selection) {
		name, ok := s.Attr("name")
		if !ok {
			return
		}
		val := s.AttrOr("value", "")
		if goquery.NodeName(s) == "select" {
			val = s.Find("option[selected]").AttrOr("value", "")
		}
		form.Set(name, val)
	})
	for k, v := range set {
		form.Set(k, v)
	}
	form.Set("ICAction", action)

	res, err := c.http.PostForm(searchURL, form)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	return goquery.NewDocumentFromReader(res.Body)
}

const fieldTerm = "CLASS_SRCH_WRK2_STRM$35$"

func (c *Client) SetTerm(doc *goquery.Document, term string) (*goquery.Document, error) {
	return c.submit(doc, fieldTerm, map[string]string{fieldTerm: term})
}

const (
	fieldSubject = "SSR_CLSRCH_WRK_SUBJECT_SRCH$0"
	fieldNumber  = "SSR_CLSRCH_WRK_CATALOG_NBR$1"
	actionSearch = "CLASS_SRCH_WRK2_SSR_PB_CLASS_SRCH"
)

func (c *Client) Search(doc *goquery.Document, subject, number string) (*goquery.Document, error) {
	res, err := c.submit(doc, actionSearch, map[string]string{
		fieldSubject: subject,
		fieldNumber:  number,
	})
	if err != nil {
		return nil, err
	}

	if strings.Contains(res.Text(), "would you like to continue") {
		return c.submit(res, "#ICSave", nil)
	}
	return res, nil
}
