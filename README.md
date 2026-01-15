# product inventory system

hey, this is a simple inventory management system built using go and sveltekit. it helps manage products, variants, and stock levels.

## requirements
- go (1.23+)
- node.js (v18+)
- postgresql database

## how to run it

### 1. database
first, create a postgres database named `product_inventory`. the gorm will automatically create tables when we run the backend, we used the automigrate feature.

### 2. backend (go)
open a terminal in the `backend` folder and run:
```bash
go mod tidy
go run main.go
```
it will start on port 8056.

### 3. frontend (sveltekit)
open another terminal in the `frontend` folder and run:
```bash
npm install
npm run dev
```
then open `http://localhost:5173` in your browser.

## features
- create products with multiple variants (like size, color)
- add or remove stock easily
- check stock reports by date
- simple and clean ui
