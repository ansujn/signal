import React, { useState, useEffect } from 'react';
import axios from 'axios';
import { Play, Pause, Trash2, Activity, Clock } from 'lucide-react';

const StrategyList = ({ onSelect, selectedId }) => {
    const [strategies, setStrategies] = useState([]);
    const [stats, setStats] = useState({}); // Mock stats for UI

    const fetchStrategies = async () => {
        try {
            const res = await axios.get('http://localhost:8080/strategies');
            setStrategies(res.data);
        } catch (err) {
            console.error(err);
        }
    };

    useEffect(() => {
        fetchStrategies();
        const interval = setInterval(fetchStrategies, 2000);
        return () => clearInterval(interval);
    }, []);

    const toggleStatus = async (id, currentStatus) => {
        const newStatus = currentStatus === 'active' ? 'paused' : 'active';
        try {
            await axios.patch(`http://localhost:8080/strategies/${id}/status`, { status: newStatus });
            fetchStrategies();
        } catch (err) {
            console.error(err);
            alert("Failed to update status");
        }
    };

    return (
        <div className="bg-white rounded-xl border border-gray-200 shadow-sm flex flex-col h-full overflow-hidden">
            <div className="p-4 border-b border-gray-100 flex justify-between items-center bg-gray-50/50">
                <h3 className="font-bold text-slate-800 flex items-center gap-2">
                    <Activity className="w-4 h-4 text-blue-600" />
                    Strategies
                </h3>
                <span className="bg-blue-100 text-blue-700 text-xs px-2 py-0.5 rounded-full font-bold">
                    {strategies.length} Total
                </span>
            </div>

            <div className="overflow-y-auto flex-1 p-2 space-y-2 custom-scrollbar">
                {strategies.length === 0 && (
                    <div className="text-center py-10 text-slate-400 text-sm">
                        No strategies yet. <br /> Create one!
                    </div>
                )}

                {strategies.map(strat => (
                    <div
                        key={strat.id}
                        onClick={() => onSelect(strat.id)}
                        className={`
                            p-3 rounded-lg border transition-all cursor-pointer relative group
                            ${selectedId === strat.id ? 'border-blue-500 bg-blue-50 ring-1 ring-blue-200' : 'border-gray-100 hover:border-gray-300 bg-white'}
                        `}
                    >
                        <div className="flex justify-between items-start mb-2">
                            <div>
                                <h4 className="font-bold text-sm text-slate-800">{strat.name}</h4>
                                <div className="text-[10px] text-slate-400 font-mono mt-0.5 flex gap-2">
                                    <span className="flex items-center gap-1">
                                        <Clock className="w-3 h-3" />
                                        {new Date(strat.created_at).toLocaleDateString()}
                                    </span>
                                    <span>v{strat.version}</span>
                                </div>
                            </div>

                            <button
                                onClick={(e) => { e.stopPropagation(); toggleStatus(strat.id, strat.status); }}
                                className={`
                                    p-1.5 rounded-md transition-all flex items-center gap-1 text-[10px] font-bold uppercase tracking-wide
                                    ${strat.status === 'active'
                                        ? 'bg-green-100 text-green-700 hover:bg-green-200'
                                        : 'bg-gray-100 text-gray-500 hover:bg-gray-200'}
                                `}
                            >
                                {strat.status === 'active' ? <Pause className="w-3 h-3 fill-current" /> : <Play className="w-3 h-3 fill-current" />}
                                {strat.status}
                            </button>
                        </div>

                        {/* Status Indicator Bar */}
                        <div className={`h-1 w-full rounded-full mt-2 ${strat.status === 'active' ? 'bg-green-500 animate-pulse' : 'bg-gray-200'}`}></div>
                    </div>
                ))}
            </div>
        </div>
    );
};

export default StrategyList;
