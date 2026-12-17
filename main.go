package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"
	"regexp" 
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type Book struct {
	ID       string `json:"id" dynamodbav:"id"`
	Bookname string `json:"bookname" dynamodbav:"bookname"`
	Author   string `json:"author" dynamodbav:"author"`
}

const (
	tableName  = "books"
	bucketName = "books"
)

var (
	db       *dynamodb.Client
	s3Client *s3.Client	
)

var validID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func objectKey(id string) string { return "books/" + id + ".json" }

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

func errJSON(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}


func serverError(w http.ResponseWriter, where string, err error) {
	log.Printf("%s: %v", where, err)
	errJSON(w, http.StatusInternalServerError, "internal server error")
}

func readBook(w http.ResponseWriter, r *http.Request) (Book, bool) {
	var b Book
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		errJSON(w, http.StatusBadRequest, "invalid JSON")
		return b, false
	}
	if b.ID == "" || b.Bookname == "" || b.Author == "" {
		errJSON(w, http.StatusBadRequest, "id, bookname, and author are required")
		return b, false
	}
	return b, true
}


func isConditionFailed(err error) bool {
	var ccf *types.ConditionalCheckFailedException
	return errors.As(err, &ccf)
}


func putObject(ctx context.Context, b Book) error {
	body, err := json.Marshal(b)
	if err != nil {
		return err
	}
	_, err = s3Client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(bucketName),
		Key:         aws.String(objectKey(b.ID)),
		Body:        bytes.NewReader(body),
		ContentType: aws.String("application/json"),
	})
	return err
}

func createBook(w http.ResponseWriter, r *http.Request) {
	b, ok := readBook(w, r)
	if !ok {
		return
	}
	//For my own sanity MarshalMap takes the book and converts it into an attributevalue
	//This is what I need for the putitem for Dynamodb
	item, err := attributevalue.MarshalMap(b)
	if err != nil {
		serverError(w, "createBook marshal", err)
		return
	}
	if _, err := db.PutItem(r.Context(), &dynamodb.PutItemInput{
		TableName:           aws.String(tableName),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(id)"),
	}); err != nil {
		if isConditionFailed(err) {
			errJSON(w, http.StatusConflict, "a book with that id already exists")
			return
		}
		serverError(w, "createBook item", err)
		return
	}

	if err := putObject(r.Context(), b); err != nil {
		serverError(w, "createBook object", err)
		return
	}
	writeJSON(w, http.StatusCreated, b)
}

func getBook(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

		if !validID.MatchString(id) {
			errJSON(w, http.StatusBadRequest, "invalid id")
			return
		}
	
	out, err := db.GetItem(r.Context(), &dynamodb.GetItemInput{
		TableName: aws.String(tableName),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: id},
		},
	})
	if err != nil {
		serverError(w, "getBook", err)
		return
	}
	if out.Item == nil {
		errJSON(w, http.StatusNotFound, "book not found")
		return
	}

	var b Book
	if err := attributevalue.UnmarshalMap(out.Item, &b); err != nil {
		serverError(w, "getBook unmarshal", err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func listBooks(w http.ResponseWriter, r *http.Request) {
	out, err := db.Scan(r.Context(), &dynamodb.ScanInput{
		TableName: aws.String(tableName),
	})
	if err != nil {
		serverError(w, "listBooks", err)
		return
	}

	list := []Book{}
	if err := attributevalue.UnmarshalListOfMaps(out.Items, &list); err != nil {
		serverError(w, "listBooks unmarshal", err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}


func updateBook(w http.ResponseWriter, r *http.Request) {
	b, ok := readBook(w, r)
	if !ok {
		return
	}
	b.ID = r.PathValue("id")

	item, err := attributevalue.MarshalMap(b)
	if err != nil {
		serverError(w, "updateBook marshal", err)
		return
	}
	if _, err := db.PutItem(r.Context(), &dynamodb.PutItemInput{
		TableName:           aws.String(tableName),
		Item:                item,
		ConditionExpression: aws.String("attribute_exists(id)"),
	}); err != nil {
		if isConditionFailed(err) {
			errJSON(w, http.StatusNotFound, "book not found")
			return
		}
		serverError(w, "updateBook item", err)
		return
	}

	if err := putObject(r.Context(), b); err != nil {
		serverError(w, "updateBook object", err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func deleteBook(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if _, err := db.DeleteItem(r.Context(), &dynamodb.DeleteItemInput{
		TableName: aws.String(tableName),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: id},
		},
		ConditionExpression: aws.String("attribute_exists(id)"),
	}); err != nil {
		if isConditionFailed(err) {
			errJSON(w, http.StatusNotFound, "book not found")
			return
		}
		serverError(w, "deleteBook item", err)
		return
	}

	if _, err := s3Client.DeleteObject(r.Context(), &s3.DeleteObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(objectKey(id)),
	}); err != nil {
		serverError(w, "deleteBook object", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ensureResources creates the DynamoDB table and S3 bucket if they don't exist yet.
// Safe to run every startup: "already exists" errors are treated as success.
func ensureResources(ctx context.Context) error {
	_, err := db.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName: aws.String(tableName),
		AttributeDefinitions: []types.AttributeDefinition{
			{AttributeName: aws.String("id"), AttributeType: types.ScalarAttributeTypeS},
		},
		KeySchema: []types.KeySchemaElement{
			{AttributeName: aws.String("id"), KeyType: types.KeyTypeHash},
		},
		BillingMode: types.BillingModePayPerRequest,
	})
	var inUse *types.ResourceInUseException
	if err != nil && !errors.As(err, &inUse) {
		return err
	}
	waiter := dynamodb.NewTableExistsWaiter(db)
	if err := waiter.Wait(ctx, &dynamodb.DescribeTableInput{TableName: aws.String(tableName)}, 30*time.Second); err != nil {
		return err
	}

	_, err = s3Client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(bucketName)})
	var owned *s3types.BucketAlreadyOwnedByYou
	var exists *s3types.BucketAlreadyExists
	if err != nil && !errors.As(err, &owned) && !errors.As(err, &exists) {
		return err
	}
	return nil
}

func main() {
	awsCfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Fatalf("Cannot load the AWS configs: %s", err)
	}

	db = dynamodb.NewFromConfig(awsCfg)
	s3Client = s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = true
	})

	// Retry a few times in case LocalStack reports healthy before DynamoDB/S3 are ready.
	for attempt := 1; ; attempt++ {
		err = ensureResources(context.Background())
		if err == nil {
			break
		}
		if attempt == 10 {
			log.Fatalf("Cannot create table/bucket: %s", err)
		}
		log.Printf("waiting for AWS services (attempt %d): %s", attempt, err)
		time.Sleep(2 * time.Second)
	}
	log.Printf("table %q and bucket %q ready", tableName, bucketName)

	http.HandleFunc("POST /books", createBook)
	http.HandleFunc("GET /books", listBooks)
	http.HandleFunc("GET /books/{id}", getBook)
	http.HandleFunc("PUT /books/{id}", updateBook)
	http.HandleFunc("DELETE /books/{id}", deleteBook)
	log.Println("listening on :8000")
	log.Fatal(http.ListenAndServe(":8000", nil))
}