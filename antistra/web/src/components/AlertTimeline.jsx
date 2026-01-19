import React, { useState, useEffect } from 'react';
import axios from 'axios';
import { MessageCircle } from 'lucide-react';

const AlertTimeline = () => {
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
        <div className="flex-1 overflow-y-auto px-4 py-2 custom-scrollbar">
            {alerts.length === 0 && (
                <div className="flex flex-col items-center justify-center h-48 opacity-40">
                    <img src="https://cdni.iconscout.com/illustration/premium/thumb/empty-box-3656149-3049147.png" alt="No Data" className="w-24 grayscale" />
                    <span className="text-xs mt-2">No data</span>
                </div>
            )}

            <div className="relative border-l border-gray-200 ml-3 space-y-6 py-4">
                {alerts.map((alert, i) => (
                    <div key={i} className="ml-6 relative animate-in slide-in-from-right-4 duration-500">
                        {/* Dot */}
                        <div className="absolute -left-[31px] top-1 w-2.5 h-2.5 rounded-full border-2 border-white ring-1 ring-blue-500 bg-white"></div>

                        <div className="flex justify-between items-baseline mb-1">
                            <span className="text-xs text-slate-400 font-mono">
                                {new Date(alert.timestamp).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}
                            </span>
                        </div>

                        <div className="bg-white p-3 rounded-lg border border-gray-100 shadow-sm hover:shadow-md transition-shadow">
                            <p className="text-sm text-slate-700 leading-relaxed">
                                A <span className="font-bold text-slate-900">{alert.action}</span> signal appears at the <span className="font-bold text-slate-900">{alert.symbol || "TEST"}</span>.
                            </p>
                            <div className="mt-2 flex items-center gap-2">
                                <span className={`px-2 py-0.5 rounded text-[10px] font-bold uppercase
                                    ${alert.action === 'BUY' ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'}
                                `}>
                                    {alert.action}
                                </span>
                                <span className="text-xs text-slate-500 font-medium">${alert.price}</span>
                            </div>
                        </div>
                    </div>
                ))}
            </div>
        </div>
    );
};

export default AlertTimeline;
