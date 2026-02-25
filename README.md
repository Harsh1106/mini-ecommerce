# Mini E-Commerce Portal (Golang + React)

## Project Overview
This project is a mini e-commerce portal developed as a full-stack application using **Golang** for the backend and **React** for the frontend.

It demonstrates:
- A serverless backend deployed on AWS Lambda
- A modern React single-page application
- Proper separation of concerns
- Clean architecture and RESTful API design

The application allows users to:
- View a list of products
- Add items to a shopping cart
- View cart items
- Proceed with a mocked checkout process

---

## Technology Stack

### Backend
- Language: Golang
- Compute: AWS Lambda (custom runtime)
- API Layer: AWS API Gateway (REST API)
- Architecture Pattern: Controller → Service → Repository
- Deployment Model: Serverless

### Frontend
- Framework: React
- Routing: React Router DOM
- State Management: React Context API
- Bundler: Webpack (manual setup, no CRA)
- Server: Node.js with Express
- UI: Custom CSS (card-based layout)

---

## System Architecture

### Backend Request Flow
Client  
→ API Gateway  
→ AWS Lambda  
→ Controller  
→ Service  
→ Repository  
→ JSON Response  

### Frontend Flow
User Interface (React)  
→ REST API Calls (Axios)  
→ AWS API Gateway  
→ AWS Lambda  

---

## Deployed Backend API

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

### Backend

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


### Frontend

frontend/
├── public/
│ └── index.html
├── src/
│ ├── components/
│ ├── pages/
│ ├── context/
│ ├── services/
│ ├── styles.css
│ ├── App.jsx
│ └── index.jsx
├── server/
│ └── server.js
├── webpack.config.js
└── package.json


---

## AWS Lambda Configuration
- Runtime: Amazon Linux 2 (custom runtime for Go)
- Architecture: x86_64
- Handler: main
- Deployment Type: ZIP upload
- Logs: Amazon CloudWatch Logs

---

## Build Instructions

### Backend (AWS Lambda)
Build the Go binary for Linux:

GOOS=linux GOARCH=amd64 go build -o bootstrap


Zip the binary and upload it to AWS Lambda.

---

### Frontend
Install dependencies:

npm install


Build React application:

npm run build


Start Node server:

npm start


Frontend runs on:

http://localhost:3000


---

## Deployment Steps (High Level)

### Backend
1. Build Go binary for Linux
2. Zip the compiled binary
3. Upload ZIP to AWS Lambda
4. Create REST API using API Gateway
5. Connect API Gateway routes to Lambda
6. Deploy API to `prod` stage

### Frontend
1. Bundle React app using Webpack
2. Serve build files using Node.js (Express)
3. Connect frontend to deployed backend APIs

---

## Learning Outcomes
- Learned full-stack application development using Golang and React
- Understood serverless backend deployment using AWS Lambda
- Implemented REST APIs with proper layering
- Integrated frontend with backend using REST APIs
- Gained hands-on experience with Webpack and Node.js
- Learned frontend-backend contract alignment and debugging

---

## Author
**Harsh Raj**
