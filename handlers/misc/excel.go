package misc

import (
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
	"golang.org/x/net/html"
)

const ExcelFileType = "xlsx"
const csvFileType = "csv"
const sheetName = "Worksheet"

type Link struct {
	URL  string
	Text string
}

func CreateStyle(f *excelize.File, style *excelize.Style) int {
	styleID, err := f.NewStyle(style)
	if err != nil {
		fmt.Println("Error creating style: ", err)
		return 0
	}
	return styleID
}

func PrepareForExcel(str string) *Link {
	re := regexp.MustCompile(`(?i)<a\s+[^>]*href=["']([^"']+)["'][^>]*>(.*?)</a>`)
	matches := re.FindAllStringSubmatch(str, -1)

	if len(matches) == 0 {
		return nil
	}

	href := matches[0][1]
	text := matches[0][2]

	textRe := regexp.MustCompile(`<.*?>`)
	cleanText := textRe.ReplaceAllString(text, "")

	return &Link{
		URL:  href,
		Text: cleanText,
	}
}

func ExtractLink(str string) string {
	aTagRe := regexp.MustCompile(`(?i)<a\s+[^>]*href=["']([^"']+)["'][^>]*>`)
	aTagMatch := aTagRe.FindStringSubmatch(str)

	urlRe := regexp.MustCompile(`https?://[^\s<>"]+`)
	urlMatch := urlRe.FindString(str)

	if len(aTagMatch) > 1 {
		return aTagMatch[1]
	}

	if urlMatch != "" {
		return urlMatch
	}

	return ""
}

func RemoveTags(str string) string {
	decodedStr := html.UnescapeString(str)

	toRemove := []string{"&nbsp;", "\x08"}

	for _, remove := range toRemove {
		decodedStr = strings.ReplaceAll(decodedStr, remove, " ")
	}

	re := regexp.MustCompile(`<.*?>`)
	cleanedStr := re.ReplaceAllString(decodedStr, "")

	cleanedStr = strings.ReplaceAll(cleanedStr, "\n", " ")
	cleanedStr = strings.ReplaceAll(cleanedStr, "\r", " ")

	cleanedStr = regexp.MustCompile(`\s+`).ReplaceAllString(cleanedStr, " ")
	cleanedStr = strings.TrimSpace(cleanedStr)
	cleanedStr = strings.ReplaceAll(cleanedStr, `"`, `""`)

	return cleanedStr
}

func ConvertHtmlToRichText(taskDescription string, excelRow []interface{}, excelFile *excelize.File, cellAddr string) []interface{} {
	if !strings.Contains(taskDescription, "<a") {
		if strings.Contains(taskDescription, "<") {
			excelRow = append(excelRow, DescriptionFormatting(taskDescription))
		} else {
			excelRow = append(excelRow, RemoveTags(taskDescription))
		}
	} else {
		link := PrepareForExcel(removeSpaces(taskDescription))
		if link != nil {
			str := RemoveTags(taskDescription)
			strParts := strings.Split(str, link.Text)

			if len(strParts) >= 2 {
				richText := []excelize.RichTextRun{
					{Text: strParts[0]},
					{
						Text: " ",
					},
					{
						Text: link.Text,
						Font: &excelize.Font{
							Color:     "#0000FF",
							Underline: "single",
						},
					},
					{
						Text: " ",
					},
					{Text: strParts[1]},
				}
				excelRow = append(excelRow, richText)
			} else {
				excelRow = append(excelRow, []excelize.RichTextRun{
					{
						Text: str,
						Font: &excelize.Font{
							Color:     "#0000FF",
							Underline: "single",
						},
					},
				})
			}

			if err := excelFile.SetCellHyperLink(
				sheetName, cellAddr, link.URL, "External"); err != nil {
			}
		} else {
			excelRow = append(excelRow, RemoveTags(taskDescription))
		}
	}
	return excelRow
}

func ProcessHTML(taskDescription string, excelRow []interface{}, excelFile *excelize.File, cellAddr string, sheetName string) []interface{} {
	link := ExtractLink(taskDescription)

	excelRow = append(excelRow, DescriptionFormatting(taskDescription))

	if link != "" {
		error := excelFile.SetCellHyperLink(sheetName, cellAddr, link, "External")
		if error != nil {
			fmt.Println("Error setting hyperlink: ", error)
		}
	}

	return excelRow
}

func processNode(node *html.Node, richText *[]excelize.RichTextRun, currentFont excelize.Font, listType *string, listCounter *int) {
	hasText := false

	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == html.TextNode {
			textContent := strings.TrimSpace(child.Data)
			if textContent != "" {
				hasText = true
				if *listType == "ol" && strings.HasPrefix(textContent, strconv.Itoa(*listCounter)+".") {
					*richText = append(*richText, excelize.RichTextRun{Text: " \n", Font: &currentFont})
				}
				numberedListPattern := regexp.MustCompile(`\\.\\d+`)
				if numberedListPattern.MatchString(textContent) {
					*richText = append(*richText, excelize.RichTextRun{Text: " \n", Font: &currentFont})
				}
				textContent = strings.ReplaceAll(textContent, "<br>", " \n")
				textContent = strings.ReplaceAll(textContent, "\r\n", " \n")
				textContent = strings.ReplaceAll(textContent, "\r", " \n")
				textContent = strings.ReplaceAll(textContent, "\n", " \n")
				if len(*richText) > 1 {
					lastElement := len(*richText)
					if !strings.Contains((*richText)[lastElement-1].Text, "\n") {
						*richText = append(*richText, excelize.RichTextRun{Text: " ", Font: &currentFont})
					}
				}
				*richText = append(*richText, excelize.RichTextRun{
					Text: textContent,
					Font: &currentFont,
				})
			}
		} else if child.Type == html.ElementNode {
			newFont := currentFont
			switch strings.ToLower(child.Data) {
			case "b", "strong":
				newFont.Bold = true
				*richText = append(*richText, excelize.RichTextRun{Text: " ", Font: &newFont})
			case "i", "em":
				newFont.Italic = true
				*richText = append(*richText, excelize.RichTextRun{Text: " ", Font: &newFont})
			case "u":
				newFont.Underline = "single"
				*richText = append(*richText, excelize.RichTextRun{Text: " ", Font: &newFont})
			case "a":
				newFont.Underline = "single"
				newFont.Color = "0000FF"
				*richText = append(*richText, excelize.RichTextRun{Text: " ", Font: &newFont})
			case "br":
				if child.NextSibling != nil {
					if Contains([]string{
						"span", "a", "b", "em", "strong",
					}, strings.ToLower(child.NextSibling.Data)) {
						*richText = append(*richText, excelize.RichTextRun{Text: "\n"})
					}
				}
				if hasText {
					*richText = append(*richText, excelize.RichTextRun{Text: "\n", Font: &newFont})
				}
			case "ul":
				*listType = "ul"
				*listCounter = 0
			case "ol":
				*listType = "ol"
				*listCounter = 1
			case "li":
				if *listType == "ul" {
					*richText = append(*richText, excelize.RichTextRun{Text: " \n• ", Font: &newFont})
				} else if *listType == "ol" {
					*richText = append(*richText, excelize.RichTextRun{Text: " \n" + strconv.Itoa(*listCounter) + ". ", Font: &newFont})
					*listCounter++
				}
			case "div":
				*richText = append(*richText, excelize.RichTextRun{Text: " \n", Font: &newFont})
			case "p":
				*richText = append(*richText, excelize.RichTextRun{Text: " \n", Font: &newFont})
			case "span":
				if len(*richText) > 0 {
					lastElement := len(*richText)
					if !(strings.Contains((*richText)[lastElement-1].Text, "\n")) {
						*richText = append(*richText, excelize.RichTextRun{Text: " ", Font: &newFont})
					}
				}
			case "article":
				*richText = append(*richText, excelize.RichTextRun{Text: " \n", Font: &newFont})
			case "h1", "h2", "h3", "h4", "h5", "h6":
				*richText = append(*richText, excelize.RichTextRun{Text: " \n", Font: &newFont})
				newFont.Bold = true
			}

			for _, attr := range child.Attr {
				if attr.Key == "style" {
					if strings.Contains(attr.Val, "font-weight:bold") {
						newFont.Bold = true
					}
					if strings.Contains(attr.Val, "font-style:italic") {
						newFont.Italic = true
					}
					if strings.Contains(attr.Val, "text-decoration:underline") {
						newFont.Underline = "single"
					}
				}
			}

			if isListTag(*listType) {
				lowerChildData := strings.ToLower(child.Data)

				if !isListTag(lowerChildData) {
					if !hasListAncestor(child) {
						*richText = append(*richText, excelize.RichTextRun{Text: "\n"})
						*listType = ""
					}
				}
			}
			processNode(child, richText, newFont, listType, listCounter)
		}
	}
}

func isListTag(tag string) bool {
	return tag == "ol" || tag == "ul" || tag == "li"
}

func hasListAncestor(node *html.Node) bool {
	for ancestor := range node.Ancestors() {
		if strings.EqualFold(ancestor.Data, "li") {
			return true
		}
	}
	return false
}

func DescriptionFormatting(htmlText string) []excelize.RichTextRun {
	if htmlText == "" || strings.TrimSpace(htmlText) == "" {
		return []excelize.RichTextRun{{Text: ""}}
	}

	htmlText = strings.TrimSpace(html.UnescapeString(htmlText))
	doc, err := html.Parse(strings.NewReader("<body>" + htmlText + "</body>"))
	if err != nil {
		log.Printf("Error parsing HTML: %v", err)
		return []excelize.RichTextRun{{Text: htmlText}}
	}

	richText := []excelize.RichTextRun{}
	defaultFont := excelize.Font{
		Bold:      false,
		Italic:    false,
		Underline: "",
	}
	listCounter := 0
	listType := ""
	processNode(doc, &richText, defaultFont, &listType, &listCounter)
	if len(richText) > 0 && strings.HasPrefix(richText[0].Text, "\n") {
		richText[0].Text = strings.TrimPrefix(richText[0].Text, "\n")
	}
	return richText
}
