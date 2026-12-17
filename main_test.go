package main

// These tests talk to LocalStack. check() reads DynamoDB and S3 directly,
// so every test proves the item and the object match.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/config"
)

var mux *http.ServeMux

func TestMain(m *testing.M) {
	ctx := context.Background()
	awsCfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		panic(err)
	}
	db = dynamodb.NewFromConfig(awsCfg)
	s3Client = s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = true
	})
	if err := ensureResources(ctx); err != nil {
		panic(err)
	}

	mux = http.NewServeMux()
	mux.HandleFunc("POST /books", createBook)
	mux.HandleFunc("GET /books", listBooks)
	mux.HandleFunc("GET /books/{id}", getBook)
	mux.HandleFunc("PUT /books/{id}", updateBook)
	mux.HandleFunc("DELETE /books/{id}", deleteBook)

	os.Exit(m.Run())
}

// do sends a request to the API and returns the status code and body.
func do(method, path, body string) (int, string) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

// check fails the test unless the DynamoDB item and the S3 object for id
// both equal want. Pass nil to check that neither exists.
func check(t *testing.T, id string, want *Book) {
	t.Helper()
	ctx := context.Background()

	var item *Book
	out, err := db.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(tableName),
		Key:       map[string]types.AttributeValue{"id": &types.AttributeValueMemberS{Value: id}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Item != nil {
		item = &Book{}
		attributevalue.UnmarshalMap(out.Item, item)
	}

	var obj *Book
	if o, err := s3Client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucketName), Key: aws.String(objectKey(id)),
	}); err == nil {
		obj = &Book{}
		json.NewDecoder(o.Body).Decode(obj)
		o.Body.Close()
	}

	if want == nil {
		if item != nil || obj != nil {
			t.Fatalf("expected nothing stored, got item=%v object=%v", item, obj)
		}
		return
	}
	if item == nil || obj == nil || *item != *want || *obj != *want {
		t.Fatalf("want %v in both, got item=%v object=%v", *want, item, obj)
	}
}



func TestPostStoresItemAndObject(t *testing.T) {
	code, _ := do("POST", "/books", `{"id":"post1","bookname":"Dune","author":"Frank Herbert"}`)
	if code != 201 {
		t.Fatalf("status %d, want 201", code)
	}
	check(t, "post1", &Book{"post1", "Dune", "Frank Herbert"})
}

func TestGetReturnsStoredJSON(t *testing.T) {
	do("POST", "/books", `{"id":"get1","bookname":"Dune","author":"Frank Herbert"}`)

	code, body := do("GET", "/books/get1", "")
	if code != 200 {
		t.Fatalf("got status %d, want 200", code)
	}
	var got Book
	json.Unmarshal([]byte(body), &got)
	want := Book{"get1", "Dune", "Frank Herbert"}
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
	check(t, "get1", &want)
}

func TestGetNoResults(t *testing.T) {
	code, _ := do("GET", "/books/missing1", "")
	if code != 404 {
		t.Fatalf("got status %d, want 404", code)
	}
	check(t, "missing1", nil)
}

func TestGetNoParameters(t *testing.T) {
	do("POST", "/books", `{"id":"list1","bookname":"Dune","author":"Frank Herbert"}`)

	code, body := do("GET", "/books", "")
	if code != 200 {
		t.Fatalf("got status %d, want 200", code)
	}
	if !strings.Contains(body, `"list1"`) {
		t.Fatalf("list does not include list1: %s", body)
	}
	check(t, "list1", &Book{"list1", "Dune", "Frank Herbert"})
}

func TestGetIncorrectParameters(t *testing.T) {

	code, _ := do("GET", "/books/bad%21id", "")
	if code != 400 {
		t.Fatalf("got status %d, want 400", code)
	}
}

func TestPostDuplicate(t *testing.T) {
	do("POST", "/books", `{"id":"dup1","bookname":"Dune","author":"Frank Herbert"}`)

	code, _ := do("POST", "/books", `{"id":"dup1","bookname":"Other","author":"Someone"}`)
	if code != 409 {
		t.Fatalf("got status %d, want 409", code)
	}
	check(t, "dup1", &Book{"dup1", "Dune", "Frank Herbert"}) 
}

func TestPutUpdatesExisting(t *testing.T) {
	do("POST", "/books", `{"id":"put1","bookname":"Dune","author":"Frank Herbert"}`)

	code, _ := do("PUT", "/books/put1", `{"id":"put1","bookname":"Dune Messiah","author":"Frank Herbert"}`)
	if code != 200 {
		t.Fatalf("got status %d, want 200", code)
	}
	check(t, "put1", &Book{"put1", "Dune Messiah", "Frank Herbert"})
}

func TestPutNoValidTarget(t *testing.T) {
	code, _ := do("PUT", "/books/put404", `{"id":"put404","bookname":"Ghost","author":"Nobody"}`)
	if code != 404 {
		t.Fatalf("got status %d, want 404", code)
	}
	check(t, "put404", nil)
}

func TestDeleteRemovesItemAndObject(t *testing.T) {
	do("POST", "/books", `{"id":"del1","bookname":"Dune","author":"Frank Herbert"}`)

	code, _ := do("DELETE", "/books/del1", "")
	if code != 204 {
		t.Fatalf("got status %d, want 204", code)
	}
	check(t, "del1", nil)
}

func TestDeleteNoValidTarget(t *testing.T) {
	code, _ := do("DELETE", "/books/del404", "")
	if code != 404 {
		t.Fatalf("got status %d, want 404", code)
	}
	check(t, "del404", nil)
}