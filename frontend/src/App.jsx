import {useState} from 'react';
import './App.css';
import {GetData} from "../wailsjs/go/main/App";
import {useEffect} from 'react';

function App() {
    const [rates, setRates] = useState([]);
    const [loading, setLoading] = useState(false);
    const [search, setSearch] = useState('');

    async function fetchRates() {
        setLoading(true);
        setRates([]);
        try {
            const result = await GetData();
            setRates(result);
        } catch (err) {
            console.error(err);
        }
        setLoading(false);
    }
    useEffect(() => {
        fetchRates();
    }, []); 

    const filteredRates = rates.filter(rate => {
        if (!search.trim()) return true;
        const [currency] = rate.split(':');
        return currency.toLowerCase().includes(search.toLowerCase());
    });

    return (
        <div id="App">
            <div className="search-currency">
                <input 
                    type="search" 
                    placeholder="Search currency..." 
                    value={search}
                    onChange={(e) => setSearch(e.target.value)}
                />
            </div>
            <button className="btn" onClick={fetchRates} disabled={loading}>
                {loading ? "Loading..." : "Refresh"}
            </button>
            {filteredRates.length > 0 && (
            <div id="rates" className="rates-grid">
                {filteredRates.map((rate, index) => {
                    const [currency, value] = rate.split(':');
                    return (
                        <div key={index} className="rate-card">
                            <span className="currency">{currency}</span>
                            <span className="value">{value}</span>
                        </div>
                    );
                })}
            </div>
            )}
            {rates.length > 0 && filteredRates.length === 0 && (
                <p>Ничего не найдено</p>
            )}
        </div>
    )
}
export default App