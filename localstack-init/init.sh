#!/bin/bash
awslocal dynamodb create-table \
  --table-name books \
  --attribute-definitions AttributeName=id,AttributeType=S \
  --key-schema AttributeName=id,KeyType=HASH \
  --billing-mode PAY_PER_REQUEST
awslocal s3 mb s3://books