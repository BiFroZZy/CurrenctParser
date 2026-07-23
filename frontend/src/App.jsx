// import {useState} from 'react';
// import logo from './assets/images/logo-universal.png';
// import './App.css';
// import {Greet} from "../wailsjs/go/main/App";

// function App() {
//     const [resultText, setResultText] = useState("Please enter your name below 👇");
//     const [name, setName] = useState('');
//     const updateName = (e) => setName(e.target.value);
//     const updateResultText = (result) => setResultText(result);

//     function greet() {
//         Greet(name).then(updateResultText);
//     }
//     return (
//         <div id="App">
//             <img src={logo} id="logo" alt="logo"/>
//             <div id="result" className="result">{resultText}</div>
//             <div id="input" className="input-box">
//                 <input id="name" className="input" onChange={updateName} autoComplete="off" name="input" type="text"/>
//                 <button className="btn" onClick={greet}>Greet</button>
//             </div>
//         </div>
//     )
// }
// export default App
import {useState} from 'react';
import logo from './assets/images/logo-universal.png';
import './App.css';
import {GetData} from "../wailsjs/go/main/App";

function App() {
    const [rates, setRates] = useState(null);
    const [loading, setLoading] = useState(false);

    async function fetchRates() {
        setLoading(true);
        try {
            const result = await GetData();
            setRates(result);
        } catch (err) {
            console.error(err);
        }
        setLoading(false);
    }

    return (
        <div id="App">
            <img src={logo} id="logo" alt="logo"/>
            <button className="btn" onClick={fetchRates} disabled={loading}>
                {loading ? "Loading..." : "Get Rates"}
            </button>
            {rates && (
                <div id="rates" className="rates">
                    <pre>{JSON.stringify(rates, null, 2)}</pre>
                </div>
            )}
        </div>
    )
}
export default App