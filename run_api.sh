
set -e

docker build -t cyse6225_assignment_3 .
docker run --rm -p 8000:8000 