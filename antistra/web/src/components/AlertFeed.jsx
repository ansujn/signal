import React, { useState, useEffect } from 'react';
import axios from 'axios';
import { BellRing, ExternalLink } from 'lucide-react';

const AlertFeed = () => {
    const [alerts, setAlerts] = useState([]);

    useEffect(() => {
        const fetchAlerts = async () => {
            try {
                const res = await axios.get('http://localhost:8080/alerts');
                if (Array.isArray(res.data)) {
                    setAlerts(res.data.reverse());
                }
            } catch (err) {
                console.error(err);
            }
        };

        fetchAlerts();
        const interval = setInterval(fetchAlerts, 2000);
        return () => clearInterval(interval);
    }, []);

    return (
        <div className="h-full flex flex-col">
            <div className="flex-1 overflow-y-auto space-y-3 pr-2 custom-scrollbar">
                {alerts.length === 0 ? (
                    <div className="flex flex-col items-center justify-center h-48 text-slate-500">
                        <BellRing className="w-8 h-8 mb-2 opacity-20" />
                        <p className="text-xs">No signals generated yet</p>
                    </div>
                ) : alerts.map((alert, i) => (
                    <div key={i} className="relative group overflow-hidden bg-slate-800/40 p-4 rounded-xl border border-slate-700/50 hover:border-slate-500 transition-all">
                        {/* Visual Indicator Line */}
                        <div className={`absolute left-0 top-0 bottom-0 w-1 ${alert.action === 'BUY' ? 'bg-emerald-500' : 'bg-rose-500'}`}></div>

                        <div className="flex justify-between items-start mb-2 pl-3">
                            <span className="font-bold text-white tracking-wide">{alert.symbol}</span>
                            <span className="text-[10px] text-slate-500 font-mono uppercase">{new Date(alert.timestamp).toLocaleTimeString()}</span>
                        </div>

                        <div className="flex items-baseline gap-2 pl-3">
                            <span className={`text-xl font-black ${alert.action === 'BUY' ? 'text-emerald-400' : 'text-rose-400'}`}>
                                {alert.action}
                            </span>
                            <span className="text-sm text-slate-400 font-medium">
                                @ ${alert.price}
                            </span>
                        </div>

                        <div className="mt-3 pl-3 pt-3 border-t border-slate-700/30 flex justify-between items-center">
                            <div className="text-[10px] text-slate-500 truncate max-w-[150px]">
                                ID: {alert.strategy_id.substring(0, 8)}...
                            </div>
                            <ExternalLink className="w-3 h-3 text-slate-600 group-hover:text-slate-400 cursor-pointer" />
                        </div>
                    </div>
                ))}
            </div>
        </div>
    );
};

export default AlertFeed;
