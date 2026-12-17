# CYSE6225_assignment3

This README will detail how to use this Rest API that saves Book information as JSON files that are stored in a DynamoDB and an S3 bucket. These services are ran locally via LocalStack to emulate AWS environment. CRUD operations are available within the API and the DynamoDB and S3 bucket are synced together ensuring the data stays the same.

There are a few things required before beginning the process and are as follows:
1. Docker Desktop open and running (to run the docker containers)
2. A LocalStack account 
3. A LocalStack authentication token from the account. This will be placed in a local newly created .env file. Here's an example: LOCALSTACK_AUTH_TOKEN=TheTokenCode
4. A command line 

===main_api===

With all of those prepared open the Command line I personally prefer running the shellscripts through the Window's CMD in the folder where all of the files are located. I mentioned in the last assignment this can be run directly through the bash command line. Make sure Docker Desktop open and in the CMD use the command "C:\Program Files\Git\bin\bash.exe" run_api.sh. This uses the preset commands found in the run_api.sh to streamline the process of getting the environment ready preventing the need to begin the API and LocalStack seperatley. It should be noted the LocalStack token in your .env file otherwise it won't work.

It should be noted there's some preset .JSON files that can be used but new data can be made at any time in the CMD. The simplest way would be to use echo to more easily define the data as you'd write it in an actual .JSON file here's an example: 

echo {"id":"5","bookname":"Dune","author":"Frank Herbert"} > book5.json

After using echo to define the data plug it into any of the commands used below. As a side note this data will be saved locally to your folder for use.

To post any .JSON file to DynamoDB and S3 bucket run the command: curl -i -X POST http://localhost:8000/books -H "Content-Type: application/json" --data @book1.json. It should be followed with something looking like:
HTTP/1.1 201 Created
Content-Type: application/json
Date: Mon, 14 Dec 2026 04:43:23 GMT
Content-Length: 54

{"id":"1","bookname":"Dune","author":"Frank Herbert"}

If you want to post the .JSON file made with echo use the same command but replace --data @book1.json with --data @book5.json.

To check all the data to see if it's synced across all layers use curl -i http://localhost:8000/books to see all books data or
curl -i http://localhost:8000/books/1 to see specifically book1.json. This output should look something like:

[{"id":"1","bookname":"Dune","author":"Frank Herbert"},{"id":"5","bookname":"Dune","author":"Frank Herbert"}]

To check the DynamoDB table use: docker compose exec localstack awslocal dynamodb scan --table-name books. This shows off the entire table where the books are located. The data should look something like this if you posted both datasets:

{
    "Items": [
        {
            "author": {
                "S": "Frank Herbert"
            },
            "bookname": {
                "S": "Dune"
            },
            "id": {
                "S": "1"
            }
        },
        {
            "author": {
                "S": "Frank Herbert"
            },
            "bookname": {
                "S": "Dune"
            },
            "id": {
                "S": "5"
            }
        }
    ],
    "Count": 2,
    "ScannedCount": 2,
    "ConsumedCapacity": null
}
To check the data in the S3 bucket use the command:docker compose exec localstack awslocal s3 ls s3://books/books/ Use the command: docker compose exec localstack awslocal s3 cp s3://books/books/1.json to find a specific book id. The data should look something like this:

2026-12-14 04:35:33         53 1.json
2026-12-14 04:35:46         53 5.json


Let's say you wanted to replace the data related to the book_id 1 because the title was wrong. In this case use the command: curl -i -X PUT http://localhost:8000/books/1 -H "Content-Type: application/json" --data @book1-update.json. This command can be slotted out with any other .json file but it must have the same "id" for it to work. The output seen should look like this after using the book1-update.json.
{"id":"1","bookname":"Dune Messiah","author":"Frank Herbert"}

To delete any .json data use the command: curl -i -X DELETE http://localhost:8000/books/1. This will ensure that the delete function targets a specific book_id giving an output that should look like:
HTTP/1.1 204 No Content
Date: Mon, 14 Dec 2026 05:03:01 GMT

Now that all the crud operations are provided you can use the: docker compose exec localstack awslocal dynamodb scan --table-name books &
docker compose exec localstack awslocal s3 ls s3://books/books/ commands at any time to check the data storage.

===Test_api===

Now to how to run the test scripts. Much like in the prior steps ensure Docker desktop is open before opening a CMD spawned from the folder holding all the project files. In that new CMD run the shellscript using: "C:\Program Files\Git\bin\bash.exe" run_tests.sh. This will automatically build the test environment with LocalStack under the assumption all of the prerequisites were followed. From here the preset tests will run automatically telling you if all the functions either pass or fail. There is an automatic workflow in GitHub that can be ran automatically when changes are pushed to Main or if you go to the Actions tab and press on the workflow Cl to find the Run workflow button. This will additionally send notifications to a personalized Slack channel on whether the build passes or fails. 


Some of the work cited I used to help me in this:
https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Expressions.ConditionExpressions.html
https://dev.to/leapcell/gos-httpservemux-is-all-you-need-1mam
https://pkg.go.dev/github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue
https://golang.cafe/blog/golang-json-marshal-example
https://docs.aws.amazon.com/code-library/latest/ug/go_2_dynamodb_code_examples.html
https://github.com/localstack/localstack/blob/main/docker-compose.yml
https://docs.localstack.cloud/aws/connecting/aws-sdks/go/
https://github.com/aws/aws-sdk-go-v2#getting-started
https://pkg.go.dev/github.com/aws/aws-sdk-go-v2/service/dynamodb#pkg-functions
https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/example_dynamodb_PutItem_section.html
https://pkg.go.dev/github.com/aws/aws-sdk-go-v2/service/dynamodb#Client.PutItem
https://dev.to/samzhangjy/restful-crud-with-golang-for-beginners-23ia
https://golangtutorial.com/golang-rest-api/
https://github.com/GingFreecss2/Go-json-crud-api/blob/main/go.mod

I was having issues with the connection of my rest api with localstack. After not getting anywhere on my own I ran my codebase through Claude.This led to additions to my code that I hadn't planned on having/adjustments to some of the funcs I had written. Because of this the latter half of the development of this I used Claude more than I had planned however, I tried to be more on the side of asking questions rather than just copy pasting without at least looking. But I certainly had more of a dependency on it compared to last assignment which I'm frankly not happy about but as a silver lining I got to work on my code reading & comprehension skills. 