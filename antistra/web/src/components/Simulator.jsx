import React, { useState } from 'react';
import axios from 'axios';
import { ArrowRight, Activity } from 'lucide-react';

const Simulator = ({ strategyId }) => {
    const [price, setPrice] = useState(100);
    const [logs, setLogs] = useState([]);
    const [loading, setLoading] = useState(false);

    const handleSimulate = async () => {
        if (!strategyId) return;
        setLoading(true);
        try {
            const res = await axios.post(`http://localhost:8080/strategies/${strategyId}/evaluate`, {
                price: parseFloat(price)
            });

            const log = {
                time: new Date().toLocaleTimeString(),
                price,
                signal: res.data.signal,
                error: res.data.error
            };
            setLogs([log, ...logs]);
        } catch (err) {
            console.error(err);
        } finally {
            setLoading(false);
        }
    };

    return (
        <div className="grid grid-cols-1 md:grid-cols-2 gap-8 h-full">
            {/* Left: Controls */}
            <div className="flex flex-col justify-center space-y-6 max-w-sm">
                <div>
                    <label className="block text-sm font-bold text-slate-700 mb-2">Simulate Market Price</label>
                    <div className="flex gap-2">
                        <div className="relative flex-1">
                            <span className="absolute left-3 top-3 text-slate-400 font-serif italic">$</span>
                            <input
                                type="number"
                                value={price}
                                onChange={e => setPrice(e.target.value)}
                                className="w-full border border-gray-300 rounded-lg pl-8 pr-4 py-2.5 text-lg font-bold text-slate-800 focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500 outline-none"
                            />
                        </div>
                        <button
                            onClick={handleSimulate}
                            disabled={!strategyId || loading}
                            className="bg-slate-900 hover:bg-slate-800 text-white px-6 py-2.5 rounded-lg font-medium disabled:opacity-50 disabled:cursor-not-allowed transition-all active:scale-95"
                        >
                            {loading ? '...' : 'Push Update'}
                        </button>
                    </div>
                    {!strategyId && (
                        <p className="text-xs text-red-500 mt-2 flex items-center gap-1">
                            <Activity className="w-3 h-3" /> Select a strategy first
                        </p>
                    )}
                </div>

                <div className="p-4 bg-blue-50 rounded-xl border border-blue-100">
                    <h4 className="text-sm font-bold text-blue-800 mb-2">How it works</h4>
                    <p className="text-xs text-blue-700 leading-relaxed">
                        1. Create a "New Signal Alert" using the top right button.<br />
                        2. The system generates a strategy ID.<br />
                        3. Input a price here to simulate a live market tick.<br />
                        4. Watch for signals in the "Alerts" feed on the right.
                    </p>
                </div>
            </div>

            {/* Right: Log Output */}
            <div className="bg-gray-50 rounded-xl border border-gray-200 overflow-hidden flex flex-col max-h-[400px]">
                <div className="px-4 py-3 border-b border-gray-200 bg-white text-xs font-semibold text-slate-500 uppercase tracking-wide">
                    Engine Output Log
                </div>
                <div className="p-4 overflow-y-auto space-y-2 flex-1 font-mono text-xs">
                    {logs.length === 0 && <span className="text-slate-400">Waiting for inputs...</span>}
                    {logs.map((log, i) => (
                        <div key={i} className="flex gap-4 border-b border-gray-100 last:border-0 pb-2 mb-2 last:mb-0">
                            <span className="text-slate-400">{log.time}</span>
                            <span className="text-slate-600 font-bold w-16">${log.price}</span>
                            <div className="flex-1">
                                {log.error ? (
                                    <span className="text-red-600 bg-red-50 px-1 rounded">{log.error}</span>
                                ) : log.signal ? (
                                    <span className={log.signal.action === 'BUY' ? 'text-green-600 font-bold' : 'text-red-600 font-bold'}>
                                        {log.signal.action} SIGNAL
                                    </span>
                                ) : (
                                    <span className="text-slate-400">No Action</span>
                                )}
                            </div>
                        </div>
                    ))}
                </div>
            </div>
        </div>
    );
};

export default Simulator;
