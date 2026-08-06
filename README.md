# Parser (Atlas)

# Description
This app was created to view live currency rates. The GUI was build with Wails library

# Stack
* Golang
* JavaScript
* Wails

# How to start using the app
First of all, download npm https://nodejs.org/en/download/ and then run `npm --version` to verify. Run `go install github.com/wailsapp/wails/v2/cmd/wails@latest` and `go mod tidy` in console to download all dependencies. In CMD type root to frontend `cd ...\frontend` and run `npm install` to get `frontend\node_modules` folder.

To get free API you need to sign in here https://www.exchangerate-api.com. Create .env file in `internal/configs` fold, put this API in .env file (there is an .env.example to it).
Run `wails build` in the console to create a binary file in the `build/bin` and `frontend/dist` folders and then you can start your app.

# Screenshots

![Image alt](frontend/src/assets/images/photo_1_2026-07-29_18-38-13.jpg)
___________________________________________

![Image alt](frontend/src/assets/images/photo_2_2026-07-29_18-38-13.jpg)