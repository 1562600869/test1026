package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	dataDir     = "data"
	articlesFile = "articles.json"
	metadataFile = "metadata.json"
	paymentsFile = "payments.json"
)

type Metadata struct {
	NextID int `json:"next_id"`
}

type PaymentRecord struct {
	ArticleID int       `json:"article_id"`
	PaidAt    time.Time `json:"paid_at"`
	Fee       int       `json:"fee"`
}

func getDataPath(filename string) string {
	return filepath.Join(dataDir, filename)
}

func ensureDataDir() error {
	return os.MkdirAll(dataDir, 0755)
}

func loadArticles() ([]Article, error) {
	if err := ensureDataDir(); err != nil {
		return nil, err
	}

	path := getDataPath(articlesFile)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return []Article{}, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var articles []Article
	if len(data) == 0 {
		return []Article{}, nil
	}

	if err := json.Unmarshal(data, &articles); err != nil {
		return nil, err
	}

	return articles, nil
}

func saveArticles(articles []Article) error {
	if err := ensureDataDir(); err != nil {
		return err
	}

	data, err := json.MarshalIndent(articles, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(getDataPath(articlesFile), data, 0644)
}

func loadMetadata() (Metadata, error) {
	if err := ensureDataDir(); err != nil {
		return Metadata{}, err
	}

	path := getDataPath(metadataFile)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return Metadata{NextID: 1}, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return Metadata{}, err
	}

	var meta Metadata
	if len(data) == 0 {
		return Metadata{NextID: 1}, nil
	}

	if err := json.Unmarshal(data, &meta); err != nil {
		return Metadata{}, err
	}

	return meta, nil
}

func saveMetadata(meta Metadata) error {
	if err := ensureDataDir(); err != nil {
		return err
	}

	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(getDataPath(metadataFile), data, 0644)
}

func loadPayments() ([]PaymentRecord, error) {
	if err := ensureDataDir(); err != nil {
		return nil, err
	}

	path := getDataPath(paymentsFile)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return []PaymentRecord{}, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var payments []PaymentRecord
	if len(data) == 0 {
		return []PaymentRecord{}, nil
	}

	if err := json.Unmarshal(data, &payments); err != nil {
		return nil, err
	}

	return payments, nil
}

func savePayments(payments []PaymentRecord) error {
	if err := ensureDataDir(); err != nil {
		return err
	}

	data, err := json.MarshalIndent(payments, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(getDataPath(paymentsFile), data, 0644)
}

func generateID() (int, error) {
	meta, err := loadMetadata()
	if err != nil {
		return 0, err
	}

	id := meta.NextID
	meta.NextID++
	if err := saveMetadata(meta); err != nil {
		return 0, err
	}

	return id, nil
}

func GetArticleByID(id int) (*Article, error) {
	articles, err := loadArticles()
	if err != nil {
		return nil, err
	}

	for i := range articles {
		if articles[i].ID == id {
			return &articles[i], nil
		}
	}

	return nil, fmt.Errorf("未找到ID为 %d 的稿件", id)
}

func AddArticle(article *Article) error {
	articles, err := loadArticles()
	if err != nil {
		return err
	}

	id, err := generateID()
	if err != nil {
		return err
	}

	article.ID = id
	article.Status = StatusPending
	article.Paid = false
	article.CreatedAt = time.Now()
	article.UpdatedAt = time.Now()

	articles = append(articles, *article)
	return saveArticles(articles)
}

func UpdateArticleStatus(id int, status string) error {
	articles, err := loadArticles()
	if err != nil {
		return err
	}

	found := false
	for i := range articles {
		if articles[i].ID == id {
			articles[i].Status = status
			articles[i].UpdatedAt = time.Now()
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("未找到ID为 %d 的稿件", id)
	}

	return saveArticles(articles)
}

func MarkPayment(id int, paidAt time.Time) error {
	articles, err := loadArticles()
	if err != nil {
		return err
	}

	var foundArticle *Article
	for i := range articles {
		if articles[i].ID == id {
			articles[i].Paid = true
			articles[i].PaidAt = paidAt
			articles[i].UpdatedAt = time.Now()
			foundArticle = &articles[i]
			break
		}
	}

	if foundArticle == nil {
		return fmt.Errorf("未找到ID为 %d 的稿件", id)
	}

	if err := saveArticles(articles); err != nil {
		return err
	}

	payments, err := loadPayments()
	if err != nil {
		return err
	}

	record := PaymentRecord{
		ArticleID: id,
		PaidAt:    paidAt,
		Fee:       foundArticle.Fee,
	}
	payments = append(payments, record)

	return savePayments(payments)
}

func GetAllArticles() ([]Article, error) {
	return loadArticles()
}
