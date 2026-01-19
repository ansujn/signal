import React, { useEffect, useState } from 'react';
import axios from 'axios';
import { ArrowUpCircle, ArrowDownCircle, Clock, AlertCircle } from 'lucide-react';

const StrategySignals = ({ strategyId, selectedSymbol }) => {
    const [allSignals, setAllSignals] = useState([]);
    const [loading, setLoading] = useState(true);

    useEffect(() => {
        const fetchSignals = async () => {
            try {
                // Fetch all alerts filtered by strategy_id
                const res = await axios.get(`http://localhost:8080/alerts?strategy_id=${strategyId}`);
                setAllSignals(res.data || []);
            } catch (err) {
                console.error("Failed to fetch signals", err);
            } finally {
                setLoading(false);
            }
        };

        if (strategyId) {
            fetchSignals();
            const interval = setInterval(fetchSignals, 5000); // Poll every 5s
            return () => clearInterval(interval);
        }
    }, [strategyId]);

    const signals = selectedSymbol
        ? allSignals.filter(s => s.symbol === selectedSymbol)
        : allSignals;

    if (loading) return <div className="p-4 text-center text-slate-400 text-sm">Loading signals...</div>;

    if (signals.length === 0) {
        return (
            <div className="p-8 text-center bg-gray-50 rounded-xl border border-gray-100 mb-4">
                <AlertCircle className="w-8 h-8 text-slate-300 mx-auto mb-2" />
                <p className="text-slate-500 font-medium text-sm">No signals generated yet.</p>
                <p className="text-slate-400 text-xs">Run the strategy or simulator to generate signals.</p>
            </div>
        );
    }

    return (
        <div className="border border-gray-200 rounded-xl overflow-hidden bg-white">
            <div className="overflow-x-auto">
                <table className="w-full text-left text-sm min-w-[800px]">
                    <thead className="bg-gray-50 text-xs text-slate-500 uppercase border-b border-gray-100">
                        <tr>
                            <th className="px-4 py-3 font-medium">Time</th>
                            <th className="px-4 py-3 font-medium">Symbol</th>
                            <th className="px-4 py-3 font-medium">Type</th>
                            <th className="px-4 py-3 font-medium">Action</th>
                            <th className="px-4 py-3 font-medium">Price</th>
                            <th className="px-4 py-3 font-medium min-w-[200px]">Metadata</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-gray-50">
                        {signals.map((sig, i) => (
                            <tr key={i} className="hover:bg-slate-50 transition-colors">
                                <td className="px-4 py-3 text-slate-500 whitespace-nowrap flex items-center gap-2">
                                    <Clock className="w-3 h-3" />
                                    {new Date(sig.timestamp).toLocaleTimeString()} <span className="text-[10px] text-slate-300">{new Date(sig.timestamp).toLocaleDateString()}</span>
                                </td>
                                <td className="px-4 py-3 font-bold text-slate-700">{sig.symbol}</td>
                                <td className="px-4 py-3">
                                    <span className={`text-[10px] font-bold px-2 py-1 rounded-full uppercase
                                        ${sig.type === 'BACKTEST' ? 'bg-purple-100 text-purple-700' : 'bg-blue-100 text-blue-700'}
                                    `}>
                                        {sig.type || 'LIVE'}
                                    </span>
                                </td>
                                <td className="px-4 py-3">
                                    <span className={`flex items-center gap-1 text-xs font-bold px-2 py-1 rounded-full w-fit
                                        ${sig.action === 'BUY' ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'}
                                    `}>
                                        {sig.action === 'BUY' ? <ArrowUpCircle className="w-3 h-3" /> : <ArrowDownCircle className="w-3 h-3" />}
                                        {sig.action}
                                    </span>
                                </td>
                                <td className="px-4 py-3 font-mono text-slate-600">${sig.price.toFixed(2)}</td>
                                <td className="px-4 py-3 text-xs text-slate-400">
                                    <div className="max-w-[300px] overflow-x-auto">
                                        <pre className="whitespace-pre-wrap break-words">{sig.metadata ? JSON.stringify(sig.metadata, null, 2) : '-'}</pre>
                                    </div>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </div>
    );
};

export default StrategySignals;
