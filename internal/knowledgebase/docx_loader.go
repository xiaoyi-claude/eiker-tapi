package knowledgebase

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Document struct {
	Filename    string
	FilePath    string
	Content     string
	LastModTime time.Time
}

type KnowledgeBase struct {
	Documents []Document
	dirPath   string
	mu        sync.RWMutex
	watcher   *time.Ticker
	stopChan  chan struct{}
}

func LoadFromDir(dirPath string) (*KnowledgeBase, error) {
	kb := &KnowledgeBase{
		dirPath:  dirPath,
		stopChan: make(chan struct{}),
	}

	if err := kb.loadDocuments(); err != nil {
		return nil, err
	}

	return kb, nil
}

func (kb *KnowledgeBase) loadDocuments() error {
	kb.mu.Lock()
	defer kb.mu.Unlock()

	kb.Documents = kb.Documents[:0]

	return filepath.Walk(kb.dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(info.Name()))
		if ext != ".docx" {
			return nil
		}

		content, err := extractTextFromDocx(path)
		if err != nil {
			return fmt.Errorf("failed to extract text from %s: %w", path, err)
		}

		kb.Documents = append(kb.Documents, Document{
			Filename:    info.Name(),
			FilePath:    path,
			Content:     content,
			LastModTime: info.ModTime(),
		})

		return nil
	})
}

func (kb *KnowledgeBase) StartHotReload(interval time.Duration) {
	kb.watcher = time.NewTicker(interval)

	go func() {
		for {
			select {
			case <-kb.watcher.C:
				if err := kb.loadDocuments(); err != nil {
					fmt.Printf("Failed to reload knowledge base: %v\n", err)
				} else {
					kb.mu.RLock()
					count := len(kb.Documents)
					kb.mu.RUnlock()
					if count > 0 {
						fmt.Printf("Knowledge base reloaded: %d documents\n", count)
					}
				}
			case <-kb.stopChan:
				kb.watcher.Stop()
				return
			}
		}
	}()
}

func (kb *KnowledgeBase) StopHotReload() {
	close(kb.stopChan)
}

func (kb *KnowledgeBase) Search(query string, maxResults int) []Document {
	kb.mu.RLock()
	defer kb.mu.RUnlock()

	keywords := extractKeywords(query)

	type scoredDoc struct {
		doc   Document
		score int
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

func extractKeywords(query string) []string {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return nil
	}

	var keywords []string

	words := strings.Fields(query)
	for _, word := range words {
		word = strings.Trim(word, ".,!?;:\"'()[]{}")
		if len(word) > 0 {
			keywords = append(keywords, word)

			if len(word) >= 3 {
				for i := 0; i <= len(word)-2; i++ {
					keywords = append(keywords, word[i:i+2])
				}
			}
		}
	}

	seen := make(map[string]bool)
	var unique []string
	for _, k := range keywords {
		if !seen[k] {
			seen[k] = true
			unique = append(unique, k)
		}
	}

	return unique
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
	Tables     []xmlTable     `xml:"tbl"`
}

type xmlParagraph struct {
	Rs []xmlR `xml:"r"`
}

type xmlR struct {
	T string `xml:"t"`
}

type xmlTable struct {
	Trs []xmlTableRow `xml:"tr"`
}

type xmlTableRow struct {
	Tcs []xmlTableCell `xml:"tc"`
}

type xmlTableCell struct {
	Ps []xmlParagraph `xml:"p"`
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

	for _, tbl := range doc.Body.Tables {
		result.WriteString("\n[TABLE]\n")
		for _, tr := range tbl.Trs {
			var cells []string
			for _, tc := range tr.Tcs {
				var cellText strings.Builder
				for _, p := range tc.Ps {
					for _, run := range p.Rs {
						cellText.WriteString(run.T)
					}
				}
				cells = append(cells, strings.TrimSpace(cellText.String()))
			}
			result.WriteString("| ")
			result.WriteString(strings.Join(cells, " | "))
			result.WriteString(" |\n")
		}
		result.WriteString("[/TABLE]\n\n")
	}

	return result.String(), nil
}
