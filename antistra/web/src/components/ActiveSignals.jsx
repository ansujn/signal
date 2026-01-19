import React, { useEffect, useState } from 'react';
import axios from 'axios';
import { ArrowUpCircle, ArrowDownCircle, Clock, LayoutGrid, Zap, List } from 'lucide-react';

const ActiveSignals = ({ strategyId }) => {
    const [latestSignals, setLatestSignals] = useState([]);
    const [loading, setLoading] = useState(true);
    const [viewMode, setViewMode] = useState('grid'); // 'grid' or 'list'

    useEffect(() => {
        const fetchLatestPerSymbol = async () => {
            try {
                const res = await axios.get(`http://localhost:8080/alerts?strategy_id=${strategyId}`);
                const allSignals = res.data || [];

                // Group by symbol and take the latest (first in list usually, but let's be safe)
                const symbolMap = {};

                // Sort by timestamp descending to ensure we get the latest if the API order changes
                const sortedSignals = [...allSignals].sort((a, b) =>
                    new Date(b.timestamp) - new Date(a.timestamp)
                );

                sortedSignals.forEach(sig => {
                    if (!symbolMap[sig.symbol]) {
                        symbolMap[sig.symbol] = sig;
                    }
                });

                setLatestSignals(Object.values(symbolMap));
            } catch (err) {
                console.error("Failed to fetch portfolio signals", err);
            } finally {
                setLoading(false);
            }
        };

        if (strategyId) {
            fetchLatestPerSymbol();
            const interval = setInterval(fetchLatestPerSymbol, 5000);
            return () => clearInterval(interval);
        }
    }, [strategyId]);

    if (loading) return <div className="p-10 text-center text-slate-400">Loading portfolio status...</div>;

    if (latestSignals.length === 0) {
        return (
            <div className="p-12 text-center bg-slate-50 rounded-2xl border border-dashed border-slate-200">
                <LayoutGrid className="w-10 h-10 text-slate-300 mx-auto mb-3" />
                <h3 className="text-slate-600 font-bold">No Active Signals</h3>
                <p className="text-slate-400 text-sm mt-1">Signals will appear here once they are triggered across symbols.</p>
            </div>
        );
    }

    return (
        <div className="space-y-4">
            <div className="flex items-center justify-between mb-2">
                <h3 className="text-sm font-black text-slate-400 uppercase tracking-widest flex items-center gap-2">
                    <Zap className="w-4 h-4 text-amber-500" /> Current Multi-Symbol Status
                </h3>
                <div className="flex items-center gap-4">
                    <div className="flex bg-slate-100 p-1 rounded-lg border border-slate-200 shadow-inner">
                        <button
                            onClick={() => setViewMode('grid')}
                            className={`p-1.5 rounded-md transition-all ${viewMode === 'grid' ? 'bg-white shadow-sm text-blue-600' : 'text-slate-400 hover:text-slate-600'}`}
                            title="Grid View"
                        >
                            <LayoutGrid className="w-4 h-4" />
                        </button>
                        <button
                            onClick={() => setViewMode('list')}
                            className={`p-1.5 rounded-md transition-all ${viewMode === 'list' ? 'bg-white shadow-sm text-blue-600' : 'text-slate-400 hover:text-slate-600'}`}
                            title="List View"
                        >
                            <List className="w-4 h-4" />
                        </button>
                    </div>
                    <span className="text-[10px] font-bold text-slate-400 bg-slate-100 px-2.5 py-1 rounded-full border border-slate-200">
                        POLLING 5S
                    </span>
                </div>
            </div>

            {viewMode === 'grid' ? (
                <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
                    {latestSignals.map((sig, i) => (
                        <div key={i} className={`p-4 rounded-2xl border transition-all hover:shadow-md bg-white
                            ${sig.action === 'BUY' ? 'border-green-100 border-l-4 border-l-green-500' : 'border-red-100 border-l-4 border-l-red-500'}
                        `}>
                            <div className="flex justify-between items-start mb-3">
                                <div>
                                    <div className="text-xs font-black text-slate-400 uppercase tracking-tighter mb-0.5">SYMBOL</div>
                                    <div className="text-xl font-black text-slate-800 tracking-tight">{sig.symbol}</div>
                                </div>
                                <div className={`px-3 py-1 rounded-full text-[10px] font-black tracking-widest uppercase
                                    ${sig.type === 'BACKTEST' ? 'bg-purple-100 text-purple-700' : 'bg-blue-100 text-blue-700'}
                                `}>
                                    {sig.type || 'LIVE'}
                                </div>
                            </div>

                            <div className="flex items-center gap-3 mb-4">
                                <div className={`flex items-center gap-1.5 px-3 py-1.5 rounded-xl font-black text-sm
                                    ${sig.action === 'BUY' ? 'bg-green-50 text-green-700' : 'bg-red-50 text-red-700'}
                                `}>
                                    {sig.action === 'BUY' ? <ArrowUpCircle className="w-4 h-4" /> : <ArrowDownCircle className="w-4 h-4" />}
                                    {sig.action}
                                </div>
                                <div className="text-lg font-mono font-bold text-slate-700">
                                    ${sig.price.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}
                                </div>
                            </div>

                            <div className="pt-3 border-t border-slate-50 flex items-center justify-between text-slate-400">
                                <div className="flex items-center gap-1.5 text-[10px] font-bold uppercase tracking-wide">
                                    <Clock className="w-3 h-3" />
                                    {new Date(sig.timestamp).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' })}
                                </div>
                                <div className="text-[10px] font-medium opacity-60">
                                    {new Date(sig.timestamp).toLocaleDateString()}
                                </div>
                            </div>
                        </div>
                    ))}
                </div>
            ) : (
                <div className="bg-white border border-gray-200 rounded-2xl overflow-hidden shadow-sm">
                    <table className="w-full text-left text-sm">
                        <thead className="bg-slate-50 border-b border-gray-100 text-[10px] font-black text-slate-400 uppercase tracking-widest">
                            <tr>
                                <th className="px-6 py-4">Symbol</th>
                                <th className="px-6 py-4">State</th>
                                <th className="px-6 py-4">Last Price</th>
                                <th className="px-6 py-4">Last Updated</th>
                                <th className="px-6 py-4 text-right">Source</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-gray-50">
                            {latestSignals.map((sig, i) => (
                                <tr key={i} className="hover:bg-slate-50/50 transition-colors">
                                    <td className="px-6 py-4 font-black text-slate-800 text-base">{sig.symbol}</td>
                                    <td className="px-6 py-4">
                                        <span className={`inline-flex items-center gap-1.5 px-3 py-1 rounded-full font-black text-[11px] uppercase tracking-wide
                                            ${sig.action === 'BUY' ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'}
                                        `}>
                                            {sig.action === 'BUY' ? <ArrowUpCircle className="w-3 h-3 transition-transform" /> : <ArrowDownCircle className="w-3 h-3" />}
                                            {sig.action}
                                        </span>
                                    </td>
                                    <td className="px-6 py-4 font-mono font-bold text-slate-600">
                                        ${sig.price.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}
                                    </td>
                                    <td className="px-6 py-4">
                                        <div className="flex flex-col">
                                            <span className="text-slate-700 font-bold">{new Date(sig.timestamp).toLocaleTimeString()}</span>
                                            <span className="text-[10px] text-slate-400 uppercase font-black">{new Date(sig.timestamp).toLocaleDateString()}</span>
                                        </div>
                                    </td>
                                    <td className="px-6 py-4 text-right">
                                        <span className={`px-2 py-0.5 rounded text-[9px] font-black uppercase
                                            ${sig.type === 'BACKTEST' ? 'bg-purple-100 text-purple-600 border border-purple-200' : 'bg-blue-100 text-blue-600 border border-blue-200'}
                                        `}>
                                            {sig.type || 'LIVE'}
                                        </span>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </div>
    );
};

export default ActiveSignals;
