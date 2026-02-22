# Mini E-Commerce Backend (Go + AWS Lambda)

## Project Overview
This project is a mini e-commerce backend application built using Golang and deployed on AWS Lambda.  
It demonstrates a serverless REST API architecture with proper layering and clean code structure.

The backend supports:
- Viewing products
- Adding items to a cart
- Viewing cart items
- Performing a mock checkout

---

## Architecture
- **Language:** Golang  
- **Compute:** AWS Lambda (custom runtime)  
- **API Layer:** AWS API Gateway (REST API)  
- **Architecture Pattern:** Controller → Service → Repository  
- **Deployment Model:** Serverless  

---

## Request Flow
Client
→ API Gateway
→ AWS Lambda
→ Controller
→ Service
→ Repository
→ JSON Response

---

## Deployed API

### Base URL
https://twpc6j9le4.execute-api.eu-north-1.amazonaws.com/prod


### Available Endpoints

| HTTP Method | Endpoint   | Description             |
|------------|------------|-------------------------|
| GET        | /products  | Fetch all products      |
| GET        | /cart      | View cart items         |
| POST       | /cart      | Add item to cart        |
| POST       | /checkout  | Perform checkout        |

### Example
GET https://twpc6j9le4.execute-api.eu-north-1.amazonaws.com/prod/products


---

## Project Structure
backend/
├── controllers/
│ ├── ProductController.go
│ ├── CartCommandController.go
│ ├── CartQueryController.go
│ └── CheckoutController.go
├── services/
├── repositories/
├── entity/
├── main.go
└── go.mod


---

## AWS Lambda Configuration
- **Runtime:** Amazon Linux 2 (custom runtime for Go)
- **Architecture:** x86_64
- **Handler:** main
- **Deployment Type:** ZIP upload
- **Logs:** Amazon CloudWatch Logs

---

## Build Instructions (for AWS Lambda)

Build the Go binary for Linux:
GOOS=linux GOARCH=amd64 go build -o bootstrap


Zip the binary and upload it to AWS Lambda.

---

## Deployment Steps (High Level)
1. Build Go binary for Linux  
2. Zip the compiled binary  
3. Upload ZIP to AWS Lambda  
4. Create REST API using API Gateway  
5. Connect API Gateway routes to Lambda  
6. Deploy API to `prod` stage  

---

## Learning Outcomes
- Learned how to deploy Golang applications on AWS Lambda  
- Understood API Gateway and Lambda integration  
- Implemented layered backend architecture in Go  
- Gained hands-on experience with serverless backend development  

---

## Author
**Harsh Raj**
