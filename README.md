# Parser (Atlas)

# Description
This app was created to view live currency rates. The GUI was build with Wails library

# Stack
* Golang
* JavaScript
* Wails
* Docker
* Unit-tests

# How to start using the app
First of all, download npm https://nodejs.org/en/download/ and then run this line to verify:

    npm --version

To download all dependencies run this in console:

    go install github.com/wailsapp/wails/v2/cmd/wails@latest
    go mod tidy

In CMD type root to frontend `cd ...\frontend` and run: 

    npm install

to get `frontend\node_modules` folder.

To get free API you need to sign in here https://www.exchangerate-api.com. Create .env file in `internal/configs` fold, put this API in .env file (there is an .env.example to it).
To create a binary file in the `build/bin` and `frontend/dist` folders run in the console: 

    wails build

After this manipulations you can start your app.

# Screenshots

![Image alt](frontend/src/assets/images/photo_1_2026-07-29_18-38-13.jpg)
___________________________________________

![Image alt](frontend/src/assets/images/photo_2_2026-07-29_18-38-13.jpg)