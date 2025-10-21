import { useEffect, useState } from "react";
import { EventsOn } from "../wailsjs/runtime/runtime";
import "./App.css";

function App() {
    const [active, setActive] = useState(null);
    const [stats, setStats] = useState({});

    useEffect(() => {
        EventsOn("active-window-changed", setActive);
        EventsOn("window-stats", setStats);
    }, []);

    const formatDuration = (d) => {
        const s = Math.floor(d / 1e9);
        const min = Math.floor(s / 60);
        const sec = s % 60;
        return `${min}m ${sec}s`;
    };

    return (
        <div style={{ padding: 20, fontFamily: "sans-serif" }}>
            <h2>🎯 Активное окно</h2>
            {active ? (
                <div>
                    <b>{active.ExeName}</b>
                    <div>{active.Title}</div>
                </div>
            ) : (
                <div>Нет активного окна</div>
            )}

            <h3 style={{ marginTop: 20 }}>🕓 Время в приложениях</h3>
            <table style={{ width: "100%", borderCollapse: "collapse" }}>
                <thead>
                <tr>
                    <th align="left">Программа</th>
                    <th align="right">Время</th>
                </tr>
                </thead>
                <tbody>
                {Object.entries(stats).map(([exe, dur]) => (
                    <tr key={exe}>
                        <td>{exe}</td>
                        <td align="right">{formatDuration(dur)}</td>
                    </tr>
                ))}
                </tbody>
            </table>
        </div>
    );
}

export default App;
