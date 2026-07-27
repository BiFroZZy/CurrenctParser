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
                {loading ? "Loading..." : "Check currency..."}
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