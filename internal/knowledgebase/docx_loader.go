package knowledgebase

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Document struct {
	Filename string
	Content  string
}

type KnowledgeBase struct {
	Documents []Document
}

func LoadFromDir(dirPath string) (*KnowledgeBase, error) {
	kb := &KnowledgeBase{}

	files, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory %s: %w", dirPath, err)
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		ext := strings.ToLower(filepath.Ext(file.Name()))
		if ext != ".docx" {
			continue
		}

		docPath := filepath.Join(dirPath, file.Name())
		content, err := extractTextFromDocx(docPath)
		if err != nil {
			return nil, fmt.Errorf("failed to extract text from %s: %w", docPath, err)
		}

		kb.Documents = append(kb.Documents, Document{
			Filename: file.Name(),
			Content:  content,
		})
	}

	return kb, nil
}

func (kb *KnowledgeBase) Search(query string, maxResults int) []Document {
	queryLower := strings.ToLower(query)
	keywords := strings.Fields(queryLower)

	type scoredDoc struct {
		doc    Document
		score  int
	}

	var results []scoredDoc

	for _, doc := range kb.Documents {
		contentLower := strings.ToLower(doc.Content)
		score := 0

		for _, keyword := range keywords {
			if strings.Contains(contentLower, keyword) {
				score++
			}
		}

		if score > 0 {
			results = append(results, scoredDoc{doc: doc, score: score})
		}
	}

	for i := 0; i < len(results)-1; i++ {
		for j := i + 1; j < len(results); j++ {
			if results[j].score > results[i].score {
				results[i], results[j] = results[j], results[i]
			}
		}
	}

	var topDocs []Document
	for i := 0; i < len(results) && i < maxResults; i++ {
		topDocs = append(topDocs, results[i].doc)
	}

	return topDocs
}

func (kb *KnowledgeBase) GetCombinedContext(query string, maxChars int) string {
	docs := kb.Search(query, 3)

	var context strings.Builder
	for _, doc := range docs {
		entry := fmt.Sprintf("=== %s ===\n%s\n\n", doc.Filename, doc.Content)
		if context.Len()+len(entry) > maxChars {
			remaining := maxChars - context.Len()
			if remaining > 0 {
				context.WriteString(entry[:remaining])
			}
			break
		}
		context.WriteString(entry)
	}

	return context.String()
}

func extractTextFromDocx(docxPath string) (string, error) {
	r, err := zip.OpenReader(docxPath)
	if err != nil {
		return "", fmt.Errorf("failed to open docx: %w", err)
	}
	defer r.Close()

	var documentXML io.ReadCloser
	for _, f := range r.File {
		if f.Name == "word/document.xml" {
			documentXML, err = f.Open()
			if err != nil {
				return "", fmt.Errorf("failed to open document.xml: %w", err)
			}
			break
		}
	}

	if documentXML == nil {
		return "", fmt.Errorf("document.xml not found in docx")
	}
	defer documentXML.Close()

	return parseDocumentXML(documentXML)
}

type xmlDocument struct {
	XMLName xml.Name `xml:"document"`
	Body    xmlBody  `xml:"body"`
}

type xmlBody struct {
	Paragraphs []xmlParagraph `xml:"p"`
}

type xmlParagraph struct {
	Rs []xmlR `xml:"r"`
}

type xmlR struct {
	T string `xml:"t"`
}

func parseDocumentXML(r io.Reader) (string, error) {
	decoder := xml.NewDecoder(r)

	var doc xmlDocument
	if err := decoder.Decode(&doc); err != nil {
		return "", fmt.Errorf("failed to parse XML: %w", err)
	}

	var result strings.Builder
	for _, p := range doc.Body.Paragraphs {
		for _, run := range p.Rs {
			result.WriteString(run.T)
		}
		result.WriteString("\n")
	}

	return result.String(), nil
}
