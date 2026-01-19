import React, { useState, useEffect } from 'react';
import { Activity, Calendar, GitBranch, Layers, Eye, Code, ArrowRight, Table, BarChart2, FileText } from 'lucide-react';
import StrategySignals from './StrategySignals';
import StrategyChart from './StrategyChart';
import axios from 'axios';

const StrategyDetails = ({ strategy }) => {
    const [activeTab, setActiveTab] = useState('overview');
    const [showRawDag, setShowRawDag] = useState(false);
    const [backtesting, setBacktesting] = useState(false);
    const [backtestResult, setBacktestResult] = useState(null);
    const [selectedSymbol, setSelectedSymbol] = useState('');
    const [availableSymbols, setAvailableSymbols] = useState(['BTCUSDT']);
    const [backtestTimeframe, setBacktestTimeframe] = useState('1m');

    // Fetch available symbols from backend
    useEffect(() => {
        const fetchSymbols = async () => {
            try {
                const res = await axios.get('http://localhost:8080/market/symbols');
                if (Array.isArray(res.data) && res.data.length > 0) {
                    setAvailableSymbols(res.data);
                }
            } catch (err) {
                console.error("Failed to fetch symbols", err);
            }
        };
        fetchSymbols();
    }, []);

    if (!strategy) return null;

    const dag = strategy.dag || {};
    const rawNodes = dag.nodes || [];
    const nodes = Array.isArray(rawNodes) ? rawNodes : Object.values(rawNodes);

    // Initial symbol detection
    useEffect(() => {
        if (strategy && strategy.dag && !selectedSymbol) {
            let symbol = 'BTCUSDT';
            const rawNodes = strategy.dag.nodes || [];
            const nodes = Array.isArray(rawNodes) ? rawNodes : Object.values(rawNodes);
            const inputNode = nodes.find(n => n.type === 'INPUT');
            if (inputNode && inputNode.params && inputNode.params.symbol) {
                symbol = inputNode.params.symbol;
            }
            setSelectedSymbol(symbol);
        }
    }, [strategy, selectedSymbol, nodes]); // Added nodes to dependency array for completeness

    const runBacktest = async () => {
        setBacktesting(true);
        setBacktestResult(null);
        try {
            // Strategy-level backtest (processes all symbols in DB)
            const queryParam = `?symbol=all&timeframe=${backtestTimeframe}`;
            const response = await fetch(`http://localhost:8080/strategies/${strategy.id}/backtest${queryParam}`, {
                method: 'POST',
            });
            const data = await response.json();
            setBacktestResult(data);
        } catch (error) {
            setBacktestResult({ error: error.message });
        } finally {
            setBacktesting(false);
        }
    };

    // Helper: Map Node ID to its details
    const getNode = (id) => nodes.find(n => n.id === id);

    // Helper: Format a node into a readable string
    const formatOperand = (id) => {
        const node = getNode(id);
        if (!node) return "Unknown";
        if (node.type === 'INPUT') return "Price";
        if (node.type === 'INDICATOR') return `${node.params.indicator} (${node.params.period})`;
        return node.id;
    };

    // Reconstruct Human-Readable Rules from DAG
    const renderHumanRules = () => {
        const conditions = nodes.filter(n => n.type === 'CONDITION');
        const logicNode = nodes.find(n => n.type === 'LOGIC');
        const actionNode = nodes.find(n => n.type === 'ACTION');

        if (conditions.length === 0) return <p className="text-slate-400 italic">No rules defined.</p>;

        return (
            <div className="space-y-4">
                {conditions.map((cond, i) => (
                    <div key={i} className="bg-white p-4 rounded-xl border border-gray-200 shadow-sm flex items-center gap-3">
                        <span className="bg-blue-100 text-blue-700 text-xs font-bold px-2 py-1 rounded uppercase">Rule {i + 1}</span>
                        <div className="flex items-center gap-2 text-sm font-medium text-slate-700">
                            <span className="bg-gray-50 px-2 py-1 rounded border border-gray-200">{formatOperand(cond.inputs[0])}</span>
                            <span className="font-bold text-blue-600">{cond.params.operator}</span>
                            <span className="bg-gray-50 px-2 py-1 rounded border border-gray-200">{formatOperand(cond.inputs[1])}</span>
                        </div>
                    </div>
                ))}

                <div className="flex items-center gap-4 pt-2">
                    {logicNode && (
                        <div className="text-xs font-bold text-slate-500 uppercase bg-gray-100 px-3 py-1 rounded-full">
                            Combined with: <span className="text-slate-800">{logicNode.params.operator}</span>
                        </div>
                    )}
                    <ArrowRight className="w-4 h-4 text-slate-300" />
                    <div className={`px-4 py-2 rounded-lg text-sm font-bold flex items-center gap-2
                        ${actionNode?.params?.side === 'BUY' ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'}
                    `}>
                        Signal: {actionNode?.params?.side || 'NONE'}
                    </div>
                </div>
            </div>
        );
    };

    // Helper to render node details nicely (for Raw View)
    const renderNodeInfo = (node) => {
        switch (node.type) {
            case 'INDICATOR':
                return `${node.params.indicator} (${node.params.period})`;
            case 'CONDITION':
                return `Operator: ${node.params.operator}`;
            case 'ACTION':
                return `Signal: ${node.params.side}`;
            case 'LOGIC':
                return `Logic: ${node.params.operator}`;
            case 'INPUT':
                return `Field: ${node.params.field || 'Price'}`;
            default:
                return JSON.stringify(node.params);
        }
    };

    return (
        <div className="space-y-6 animate-in fade-in duration-300">
            {/* Header Stats */}
            <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
                <div className="bg-slate-50 p-3 rounded-xl border border-gray-100">
                    <div className="text-xs text-slate-500 uppercase font-bold mb-1 flex items-center gap-1">
                        <Activity className="w-3 h-3" /> Status
                    </div>
                    <div className={`text-sm font-bold capitalize ${strategy.status === 'active' ? 'text-green-600' : 'text-slate-700'}`}>
                        {strategy.status}
                    </div>
                </div>
                <div className="bg-slate-50 p-3 rounded-xl border border-gray-100">
                    <div className="text-xs text-slate-500 uppercase font-bold mb-1 flex items-center gap-1">
                        <Calendar className="w-3 h-3" /> Created
                    </div>
                    <div className="text-sm font-bold text-slate-700">
                        {new Date(strategy.created_at).toLocaleDateString()}
                    </div>
                </div>
                <div className="bg-slate-50 p-3 rounded-xl border border-gray-100">
                    <div className="text-xs text-slate-500 uppercase font-bold mb-1 flex items-center gap-1">
                        <GitBranch className="w-3 h-3" /> Version
                    </div>
                    <div className="text-sm font-bold text-slate-700">
                        v{strategy.version}
                    </div>
                </div>
                <div className="bg-slate-50 p-3 rounded-xl border border-gray-100">
                    <div className="text-xs text-slate-500 uppercase font-bold mb-1 flex items-center gap-1">
                        <Layers className="w-3 h-3" /> Nodes
                    </div>
                    <div className="text-sm font-bold text-slate-700">
                        {nodes.length}
                    </div>
                </div>
            </div>

            {/* Tab Navigation header */}
            <div className="flex flex-wrap items-center gap-4 border-b border-gray-200 pb-px">
                <div className="flex">
                    <button
                        onClick={() => setActiveTab('overview')}
                        className={`px-4 py-2 text-sm font-medium flex items-center gap-2 border-b-2 transition-colors
                            ${activeTab === 'overview' ? 'border-blue-500 text-blue-600' : 'border-transparent text-slate-500 hover:text-slate-700'}
                        `}
                    >
                        <FileText className="w-4 h-4" /> Overview
                    </button>
                    <button
                        onClick={() => setActiveTab('signals')}
                        className={`px-4 py-2 text-sm font-medium flex items-center gap-2 border-b-2 transition-colors
                            ${activeTab === 'signals' ? 'border-blue-500 text-blue-600' : 'border-transparent text-slate-500 hover:text-slate-700'}
                        `}
                    >
                        <Table className="w-4 h-4" /> Signals
                    </button>
                    <button
                        onClick={() => setActiveTab('chart')}
                        className={`px-4 py-2 text-sm font-medium flex items-center gap-2 border-b-2 transition-colors
                            ${activeTab === 'chart' ? 'border-blue-500 text-blue-600' : 'border-transparent text-slate-500 hover:text-slate-700'}
                        `}
                    >
                        <BarChart2 className="w-4 h-4" /> Chart Visualizer
                    </button>
                    <button
                        onClick={() => setActiveTab('backtest')}
                        className={`px-4 py-2 text-sm font-medium flex items-center gap-2 border-b-2 transition-colors
                            ${activeTab === 'backtest' ? 'border-blue-500 text-blue-600' : 'border-transparent text-slate-500 hover:text-slate-700'}
                        `}
                    >
                        <Activity className="w-4 h-4" /> Backtest
                    </button>
                </div>

                <div className="hidden md:block h-6 w-px bg-gray-200"></div>

                {/* Global Symbol Selector for active view */}
                <div className="flex items-center gap-2 ml-auto lg:ml-0 pr-4">
                    <span className="text-[10px] font-bold text-slate-400 uppercase tracking-widest">Active View:</span>
                    <select
                        value={selectedSymbol}
                        onChange={(e) => setSelectedSymbol(e.target.value)}
                        className="bg-gray-50 border border-gray-200 rounded-lg px-3 py-1 text-sm font-bold text-slate-700 focus:outline-none focus:ring-2 focus:ring-blue-500 transition-all cursor-pointer hover:bg-white"
                    >
                        {availableSymbols.map(s => (
                            <option key={s} value={s}>{s}</option>
                        ))}
                    </select>
                </div>
            </div>

            {/* Tab Contents */}
            {activeTab === 'backtest' && (
                <div className="space-y-6 animate-in slide-in-from-bottom-4 duration-300">
                    <div className="bg-white p-6 rounded-2xl border border-gray-100 shadow-sm space-y-4">
                        <div className="flex items-center justify-between border-b border-gray-50 pb-4">
                            <div>
                                <h3 className="text-lg font-bold text-slate-800">Strategy Backtest</h3>
                                <p className="text-sm text-slate-500">Run this strategy against historical data across all symbols.</p>
                            </div>
                            <div className="flex items-center gap-4">
                                <div className="flex items-center gap-2 bg-slate-100/50 p-2 rounded-xl border border-slate-200">
                                    <span className="text-[10px] font-extrabold text-slate-400 uppercase pl-1">Target Timeframe</span>
                                    <select
                                        value={backtestTimeframe}
                                        onChange={(e) => setBacktestTimeframe(e.target.value)}
                                        className="bg-white border border-gray-200 rounded-lg px-3 py-1 text-sm font-bold text-slate-700 focus:outline-none"
                                    >
                                        <option value="1m">1 minute</option>
                                        <option value="5m">5 minutes</option>
                                        <option value="15m">15 minutes</option>
                                        <option value="1h">1 hour</option>
                                        <option value="4h">4 hours</option>
                                    </select>
                                </div>
                                <button
                                    onClick={runBacktest}
                                    disabled={backtesting}
                                    className="px-6 py-2.5 bg-purple-600 text-white rounded-xl font-bold text-sm hover:bg-purple-700 disabled:opacity-50 disabled:cursor-not-allowed transition-all shadow-md flex items-center gap-2"
                                >
                                    {backtesting ? (
                                        <>
                                            <div className="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
                                            Running Simulation...
                                        </>
                                    ) : (
                                        <>
                                            <Activity className="w-4 h-4" />
                                            Run Multi-Symbol Backtest
                                        </>
                                    )}
                                </button>
                            </div>
                        </div>

                        {/* Results Section */}
                        {backtestResult && (
                            <div className={`p-6 rounded-xl animate-in fade-in zoom-in-95 duration-300 ${backtestResult.error ? 'bg-red-50 border border-red-100' : 'bg-green-50/50 border border-green-100'}`}>
                                {backtestResult.error ? (
                                    <p className="text-red-700 font-medium">Error: {backtestResult.error}</p>
                                ) : (
                                    <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
                                        <div className="space-y-1">
                                            <span className="text-[10px] font-bold text-green-600 uppercase tracking-wider">Symbols Processed</span>
                                            <div className="text-2xl font-black text-green-900">{backtestResult.symbols_processed}</div>
                                        </div>
                                        <div className="space-y-1">
                                            <span className="text-[10px] font-bold text-green-600 uppercase tracking-wider">Signals Generated</span>
                                            <div className="text-2xl font-black text-green-900">{backtestResult.signals_generated}</div>
                                        </div>
                                        <div className="space-y-1">
                                            <span className="text-[10px] font-bold text-green-600 uppercase tracking-wider">Status</span>
                                            <div className="text-sm font-bold text-green-800 bg-white/50 px-3 py-1 rounded-full border border-green-200 w-fit">SIMULATION COMPLETE</div>
                                        </div>
                                    </div>
                                )}
                            </div>
                        )}

                        <div className="p-4 bg-blue-50/30 rounded-xl border border-blue-100/50 flex gap-3">
                            <Layers className="w-5 h-5 text-blue-400 shrink-0" />
                            <div className="text-xs text-blue-700 leading-relaxed">
                                <b>Note:</b> Backtesting processes all symbols currently in the market data store using the specified timeframe aggregation.
                                Signals generated will be tagged as <b>(BT)</b> and can be viewed in the "Signals" and "Chart Visualizer" tabs by selecting the respective symbol.
                            </div>
                        </div>
                    </div>
                </div>
            )}

            {/* Overview Tab */}
            {activeTab === 'overview' && (
                <>
                    {/* Human Readable Rules */}
                    <div className="bg-gray-50/50 rounded-xl border border-gray-200 p-6">
                        <div className="flex justify-between items-center mb-4">
                            <h4 className="font-bold text-slate-700 pb-1 border-b-2 border-blue-500 inline-block">Strategy Logic</h4>
                            <button
                                onClick={() => setShowRawDag(!showRawDag)}
                                className="text-xs flex items-center gap-1 text-slate-500 hover:text-blue-600 font-medium transition-colors"
                            >
                                {showRawDag ? <Eye className="w-3 h-3" /> : <Code className="w-3 h-3" />}
                                {showRawDag ? "Hide Internals" : "View DAG Internals"}
                            </button>
                        </div>

                        {renderHumanRules()}
                    </div>

                    {/* DAG Visualizer (Raw View - Collapsible) */}
                    {showRawDag && (
                        <div className="border border-gray-200 rounded-xl overflow-hidden mt-4 animate-in slide-in-from-top-2">
                            <div className="bg-slate-100 px-4 py-2 border-b border-gray-200 text-xs font-bold text-slate-500 uppercase">
                                Internal Execution Graph
                            </div>
                            <div className="bg-white overflow-x-auto">
                                <table className="w-full text-left text-sm">
                                    <thead className="bg-gray-50/50 text-xs text-slate-500 uppercase">
                                        <tr>
                                            <th className="px-4 py-2 font-medium">ID</th>
                                            <th className="px-4 py-2 font-medium">Type</th>
                                            <th className="px-4 py-2 font-medium">Configuration</th>
                                            <th className="px-4 py-2 font-medium">Inputs</th>
                                        </tr>
                                    </thead>
                                    <tbody className="divide-y divide-gray-100">
                                        {nodes.map(node => (
                                            <tr key={node.id} className="hover:bg-slate-50 transition-colors">
                                                <td className="px-4 py-2 font-mono text-slate-500 text-xs">{node.id}</td>
                                                <td className="px-4 py-2">
                                                    <span className={`px-2 py-0.5 rounded text-[10px] font-bold uppercase
                                                        ${node.type === 'ACTION' ? 'bg-purple-100 text-purple-700' :
                                                            node.type === 'CONDITION' ? 'bg-orange-100 text-orange-700' :
                                                                node.type === 'INDICATOR' ? 'bg-blue-100 text-blue-700' :
                                                                    'bg-gray-100 text-gray-600'}`
                                                    }>
                                                        {node.type}
                                                    </span>
                                                </td>
                                                <td className="px-4 py-2 font-medium text-slate-700 text-xs">
                                                    {renderNodeInfo(node)}
                                                </td>
                                                <td className="px-4 py-2 text-slate-400 text-xs">
                                                    {node.inputs ? node.inputs.join(', ') : '-'}
                                                </td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                        </div>
                    )}

                    <div className="p-4 bg-blue-50 text-blue-700 text-xs rounded-lg border border-blue-100">
                        This is a view of the execution graph. Data flows from Inputs → Indicators → Conditions → Action.
                    </div>
                </>
            )}

            {activeTab === 'signals' && <StrategySignals strategyId={strategy.id} selectedSymbol={selectedSymbol} />}

            {activeTab === 'chart' && (
                <StrategyChart
                    strategy={strategy}
                    selectedSymbol={selectedSymbol}
                    setSelectedSymbol={setSelectedSymbol}
                />
            )}

        </div>
    );
};

export default StrategyDetails;
