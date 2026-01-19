import React, { useState, useEffect } from 'react';
import axios from 'axios';
import StrategyList from './StrategyList';
import Simulator from './Simulator';
import StrategyDetails from './StrategyDetails';
import ActiveSignals from './ActiveSignals';
import { LayoutDashboard, FileText, PlayCircle, Zap } from 'lucide-react';

const StrategyDashboard = ({ onSelectStrategy }) => {
    const [selectedId, setSelectedId] = useState(null);
    const [selectedStrategy, setSelectedStrategy] = useState(null);
    const [activeTab, setActiveTab] = useState('details'); // 'details' or 'simulator'

    // Fetch full strategy details when ID changes
    useEffect(() => {
        const fetchDetails = async () => {
            if (!selectedId) {
                setSelectedStrategy(null);
                return;
            }
            try {
                const res = await axios.get(`http://localhost:8080/strategies/${selectedId}`);
                setSelectedStrategy(res.data);
            } catch (err) {
                console.error(err);
            }
        };
        fetchDetails();
    }, [selectedId]);

    return (
        <div className="flex flex-col h-[650px]">
            {/* Header */}
            <div className="flex items-center gap-2 mb-4">
                <LayoutDashboard className="w-5 h-5 text-slate-500" />
                <h2 className="font-bold text-lg text-slate-800">Strategy Dashboard</h2>
            </div>

            <div className="flex gap-6 h-full">
                {/* Left: List */}
                <div className="w-1/3 h-full">
                    <StrategyList
                        selectedId={selectedId}
                        onSelect={(id) => {
                            setSelectedId(id);
                            onSelectStrategy(id);
                            setActiveTab('details'); // Reset to details on change
                        }}
                    />
                </div>

                {/* Right: Tabs & Content */}
                <div className="flex-1 bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden flex flex-col">
                    {selectedId && selectedStrategy ? (
                        <>
                            {/* Tabs */}
                            <div className="flex border-b border-gray-100">
                                <button
                                    onClick={() => setActiveTab('details')}
                                    className={`flex-1 py-3 text-sm font-bold flex items-center justify-center gap-2 transition-all border-b-2
                                        ${activeTab === 'details' ? 'border-blue-600 text-blue-600 bg-blue-50/50' : 'border-transparent text-slate-500 hover:text-slate-700 hover:bg-gray-50'}
                                    `}
                                >
                                    <FileText className="w-4 h-4" /> Returns & Config
                                </button>
                                <button
                                    onClick={() => setActiveTab('active-signals')}
                                    className={`flex-1 py-3 text-sm font-bold flex items-center justify-center gap-2 transition-all border-b-2
                                        ${activeTab === 'active-signals' ? 'border-purple-500 text-purple-600 bg-purple-50/50' : 'border-transparent text-slate-500 hover:text-slate-700 hover:bg-gray-50'}
                                    `}
                                >
                                    <Zap className="w-4 h-4" /> Active Signals
                                </button>
                                <button
                                    onClick={() => setActiveTab('simulator')}
                                    className={`flex-1 py-3 text-sm font-bold flex items-center justify-center gap-2 transition-all border-b-2
                                        ${activeTab === 'simulator' ? 'border-amber-500 text-amber-600 bg-amber-50/50' : 'border-transparent text-slate-500 hover:text-slate-700 hover:bg-gray-50'}
                                    `}
                                >
                                    <PlayCircle className="w-4 h-4" /> Live Simulator
                                </button>
                            </div>

                            {/* Content */}
                            <div className="flex-1 p-6 overflow-y-auto">
                                <div className="mb-4">
                                    <h3 className="text-xl font-bold text-slate-800">{selectedStrategy.name}</h3>
                                    <p className="text-xs text-slate-400 font-mono">ID: {selectedStrategy.id}</p>
                                </div>

                                {activeTab === 'details' ? (
                                    <StrategyDetails strategy={selectedStrategy} />
                                ) : activeTab === 'active-signals' ? (
                                    <ActiveSignals strategyId={selectedId} />
                                ) : (
                                    <Simulator strategyId={selectedId} />
                                )}
                            </div>
                        </>
                    ) : (
                        <div className="h-full flex flex-col items-center justify-center text-slate-400">
                            <div className="bg-gray-50 p-4 rounded-full mb-4">
                                <LayoutDashboard className="w-8 h-8 opacity-50" />
                            </div>
                            <p className="font-medium">Select a strategy from the left</p>
                            <p className="text-xs mt-1 opacity-70">View configuration and run simulations</p>
                        </div>
                    )}
                </div>
            </div>
        </div>
    );
};

export default StrategyDashboard;
