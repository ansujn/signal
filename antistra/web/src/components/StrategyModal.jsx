import React, { useState } from 'react';
import axios from 'axios';
import { X, Plus, Trash2, Save, Play, ArrowRightLeft, TrendingUp, TrendingDown, Clock, Hash } from 'lucide-react';

const StrategyModal = ({ onClose, onSuccess }) => {
    const [name, setName] = useState('');
    const [timeframe, setTimeframe] = useState('1m');

    // Independent rules for BUY and SELL
    const [buyRules, setBuyRules] = useState([
        {
            left: { type: 'INDICATOR', name: 'RSI', period: 10 },
            op: '<',
            right: { type: 'CONSTANT', value: 30 }
        }
    ]);
    const [sellRules, setSellRules] = useState([
        {
            left: { type: 'INDICATOR', name: 'RSI', period: 10 },
            op: '>',
            right: { type: 'CONSTANT', value: 70 }
        }
    ]);

    const [logicOpBuy, setLogicOpBuy] = useState('AND');
    const [logicOpSell, setLogicOpSell] = useState('AND');

    const indicators = ['SMA', 'EMA', 'RSI', 'MACD'];
    const operators = ['>', '<', '>=', '<=', '=='];
    const timeframes = ['1m', '5m', '15m', '1h', '4h', '1d'];

    const addRule = (side) => {
        const newRule = {
            left: { type: 'INDICATOR', name: 'SMA', period: 14 },
            op: '>',
            right: { type: 'PRICE' }
        };
        if (side === 'BUY') setBuyRules([...buyRules, newRule]);
        else setSellRules([...sellRules, newRule]);
    };

    const removeRule = (side, idx) => {
        if (side === 'BUY') setBuyRules(buyRules.filter((_, i) => i !== idx));
        else setSellRules(sellRules.filter((_, i) => i !== idx));
    };

    const updateRule = (side, idx, part, field, val) => {
        const rules = side === 'BUY' ? [...buyRules] : [...sellRules];
        if (part === 'root') {
            rules[idx][field] = val;
        } else {
            rules[idx][part][field] = val;
        }
        if (side === 'BUY') setBuyRules(rules);
        else setSellRules(rules);
    };

    const buildDAGSection = (sideRules, logicOp, sideAction, startId, nodes) => {
        let currentId = startId;
        const conditionNodeIds = [];

        sideRules.forEach((rule) => {
            // LEFT OPERAND
            const leftId = (currentId++).toString();
            nodes.push({
                id: leftId,
                type: "INDICATOR",
                inputs: ["1"], // Always from Price Input for now
                params: {
                    indicator: rule.left.name,
                    period: parseInt(rule.left.period)
                }
            });

            // RIGHT OPERAND
            let rightId;
            if (rule.right.type === 'PRICE') {
                rightId = "1";
            } else if (rule.right.type === 'CONSTANT') {
                rightId = (currentId++).toString();
                nodes.push({
                    id: rightId,
                    type: "CONSTANT",
                    params: { value: parseFloat(rule.right.value) }
                });
            } else if (rule.right.type === 'INDICATOR') {
                rightId = (currentId++).toString();
                nodes.push({
                    id: rightId,
                    type: "INDICATOR",
                    inputs: ["1"],
                    params: {
                        indicator: rule.right.name,
                        period: parseInt(rule.right.period)
                    }
                });
            }

            // CONDITION
            const condId = (currentId++).toString();
            nodes.push({
                id: condId,
                type: "CONDITION",
                inputs: [leftId, rightId],
                params: { operator: rule.op }
            });
            conditionNodeIds.push(condId);
        });

        // LOGIC + ACTION
        let lastNodeId = "";
        if (conditionNodeIds.length === 1) {
            lastNodeId = conditionNodeIds[0];
        } else {
            const logicId = (currentId++).toString();
            nodes.push({
                id: logicId,
                type: "LOGIC",
                inputs: conditionNodeIds,
                params: { operator: logicOp }
            });
            lastNodeId = logicId;
        }

        const actionId = (currentId++).toString();
        nodes.push({
            id: actionId,
            type: "ACTION",
            inputs: [lastNodeId],
            params: { side: sideAction }
        });

        return currentId;
    };

    const buildDAG = () => {
        const nodes = [
            { id: "1", type: "INPUT", params: { field: "price" } }
        ];

        let nextId = 2;
        // Build BUY path
        if (buyRules.length > 0) {
            nextId = buildDAGSection(buyRules, logicOpBuy, 'BUY', nextId, nodes);
        }
        // Build SELL path
        if (sellRules.length > 0) {
            nextId = buildDAGSection(sellRules, logicOpSell, 'SELL', nextId, nodes);
        }

        return { nodes };
    };

    const handleDeploy = async () => {
        if (!name) return alert("Enter strategy name");
        if (buyRules.length === 0 && sellRules.length === 0) return alert("Add at least one rule (BUY or SELL)");

        const dag = buildDAG();
        try {
            const res = await axios.post('http://localhost:8080/strategies', {
                name,
                timeframe,
                dag
            });
            onSuccess(res.data.id);
        } catch (e) {
            alert("Deploy Error: " + (e.response?.data?.error || e.message));
        }
    };

    const RuleList = ({ side, rules, logicOp, setLogicOp }) => (
        <div className="space-y-4">
            <div className="flex justify-between items-center pb-2 border-b border-gray-100">
                <div className="flex items-center gap-2">
                    {side === 'BUY' ? <TrendingUp className="w-4 h-4 text-green-500" /> : <TrendingDown className="w-4 h-4 text-red-500" />}
                    <label className="text-sm font-bold text-slate-700">{side} Logic</label>
                </div>
                {rules.length > 1 && (
                    <div className="flex bg-slate-100 p-1 rounded-lg">
                        <button
                            onClick={() => setLogicOp('AND')}
                            className={`px-3 py-1 text-xs font-bold rounded ${logicOp === 'AND' ? 'bg-white shadow text-blue-600' : 'text-slate-500 hover:text-slate-700'}`}
                        >AND</button>
                        <button
                            onClick={() => setLogicOp('OR')}
                            className={`px-3 py-1 text-xs font-bold rounded ${logicOp === 'OR' ? 'bg-white shadow text-blue-600' : 'text-slate-500 hover:text-slate-700'}`}
                        >OR</button>
                    </div>
                )}
            </div>

            <div className="space-y-3">
                {rules.map((rule, i) => (
                    <div key={i} className="flex flex-wrap gap-2 items-center bg-gray-50/50 p-4 rounded-xl border border-gray-100 relative group">
                        {i > 0 && <span className="text-[10px] font-black text-slate-300 px-2 absolute -top-2 left-4 bg-white border rounded tracking-widest">{logicOp}</span>}

                        {/* LEFT SIDE: Indicator */}
                        <div className="flex items-center gap-2 bg-white p-2 rounded-lg border border-gray-200 shadow-sm">
                            <select
                                value={rule.left.name} onChange={e => updateRule(side, i, 'left', 'name', e.target.value)}
                                className="text-sm font-bold text-slate-700 bg-transparent outline-none w-16"
                            >
                                {indicators.map(ind => <option key={ind}>{ind}</option>)}
                            </select>
                            <div className="w-px h-4 bg-gray-200"></div>
                            <input
                                type="number" value={rule.left.period} onChange={e => updateRule(side, i, 'left', 'period', e.target.value)}
                                className="w-10 text-sm text-center outline-none font-medium" title="Period"
                            />
                        </div>

                        {/* OPERATOR */}
                        <select
                            value={rule.op} onChange={e => updateRule(side, i, 'root', 'op', e.target.value)}
                            className="bg-slate-100 rounded-lg px-2 py-2 text-sm font-bold text-slate-600 cursor-pointer hover:bg-slate-200 transition-colors"
                        >
                            {operators.map(op => <option key={op}>{op}</option>)}
                        </select>

                        {/* RIGHT SIDE */}
                        <div className="flex items-center gap-2 bg-white p-2 rounded-lg border border-gray-200 shadow-sm flex-1 min-w-[220px]">
                            <select
                                value={rule.right.type} onChange={e => updateRule(side, i, 'right', 'type', e.target.value)}
                                className="text-[10px] font-black text-blue-600 bg-blue-50 rounded px-2 py-1 outline-none uppercase"
                            >
                                <option value="PRICE">Price</option>
                                <option value="INDICATOR">Indicator</option>
                                <option value="CONSTANT">Value</option>
                            </select>

                            {rule.right.type === 'INDICATOR' && (
                                <>
                                    <div className="w-px h-4 bg-gray-200"></div>
                                    <select
                                        value={rule.right.name} onChange={e => updateRule(side, i, 'right', 'name', e.target.value)}
                                        className="text-sm font-bold text-slate-700 bg-transparent outline-none w-16"
                                    >
                                        {indicators.map(ind => <option key={ind}>{ind}</option>)}
                                    </select>
                                    <div className="w-px h-4 bg-gray-200"></div>
                                    <input
                                        type="number" value={rule.right.period} onChange={e => updateRule(side, i, 'right', 'period', e.target.value)}
                                        className="w-10 text-sm text-center outline-none font-medium"
                                    />
                                </>
                            )}

                            {rule.right.type === 'CONSTANT' && (
                                <>
                                    <div className="w-px h-4 bg-gray-200"></div>
                                    <input
                                        type="number" value={rule.right.value} onChange={e => updateRule(side, i, 'right', 'value', e.target.value)}
                                        className="flex-1 text-sm font-bold text-blue-700 outline-none px-2"
                                        placeholder="0.00"
                                    />
                                </>
                            )}

                            {rule.right.type === 'PRICE' && (
                                <span className="text-[10px] font-bold text-slate-400 pl-2 uppercase tracking-tight">Market Price</span>
                            )}
                        </div>

                        <button onClick={() => removeRule(side, i)} className="p-2 text-slate-300 hover:text-red-500 transition-colors">
                            <Trash2 className="w-4 h-4" />
                        </button>
                    </div>
                ))}

                <button onClick={() => addRule(side)} className="w-full py-2 border border-dashed border-gray-200 rounded-xl text-xs font-bold text-slate-400 hover:border-blue-200 hover:text-blue-500 hover:bg-blue-50/30 transition-all flex items-center justify-center gap-2">
                    <Plus className="w-3 h-3" /> Add {side} Condition
                </button>
            </div>
        </div>
    );

    return (
        <div className="fixed inset-0 bg-slate-900/60 backdrop-blur-md z-50 flex items-center justify-center p-4">
            <div className="bg-white rounded-[2rem] w-full max-w-4xl shadow-2xl overflow-hidden flex flex-col max-h-[95vh] border border-white/20">
                <div className="px-8 py-6 border-b border-gray-100 flex justify-between items-center bg-gray-50/50">
                    <div>
                        <h3 className="text-2xl font-black text-slate-800 tracking-tight flex items-center gap-3">
                            <div className="bg-blue-600 p-2 rounded-xl shadow-lg shadow-blue-200">
                                <TrendingUp className="w-5 h-5 text-white" />
                            </div>
                            Strategy Studio
                        </h3>
                        <p className="text-slate-400 text-xs font-bold mt-1 uppercase tracking-widest pl-1">Dual-Flow execution engine</p>
                    </div>
                    <button onClick={onClose} className="p-2 hover:bg-gray-200 rounded-full transition-colors">
                        <X className="w-6 h-6 text-slate-400" />
                    </button>
                </div>

                <div className="p-8 overflow-y-auto flex-1 space-y-10">
                    {/* Settings Header */}
                    <div className="grid grid-cols-1 md:grid-cols-3 gap-8">
                        <div className="space-y-2 md:col-span-2">
                            <label className="text-[10px] font-black text-slate-400 uppercase tracking-widest flex items-center gap-2">
                                <Hash className="w-3 h-3" /> Strategy Identity
                            </label>
                            <input
                                value={name}
                                onChange={e => setName(e.target.value)}
                                className="w-full border-2 border-gray-100 rounded-2xl px-5 py-3 font-bold text-slate-700 focus:border-blue-500 outline-none transition-all placeholder:text-slate-300"
                                placeholder="E.g. RSI Divergence Suite"
                            />
                        </div>
                        <div className="space-y-2">
                            <label className="text-[10px] font-black text-slate-400 uppercase tracking-widest flex items-center gap-2">
                                <Clock className="w-3 h-3" /> Chart Resolution
                            </label>
                            <div className="grid grid-cols-3 gap-2 bg-gray-100 p-1 rounded-2xl">
                                {timeframes.map(tf => (
                                    <button
                                        key={tf}
                                        onClick={() => setTimeframe(tf)}
                                        className={`py-2 text-[10px] font-bold rounded-xl transition-all ${timeframe === tf ? 'bg-white shadow-sm text-blue-600' : 'text-slate-500 hover:text-slate-700'}`}
                                    >
                                        {tf}
                                    </button>
                                ))}
                            </div>
                        </div>
                    </div>

                    {/* Dual Rule Sections */}
                    <div className="grid grid-cols-1 lg:grid-cols-2 gap-10">
                        <div className="bg-white p-6 rounded-3xl border border-gray-100 shadow-sm space-y-6">
                            <RuleList side="BUY" rules={buyRules} logicOp={logicOpBuy} setLogicOp={setLogicOpBuy} />
                        </div>
                        <div className="bg-white p-6 rounded-3xl border border-gray-100 shadow-sm space-y-6">
                            <RuleList side="SELL" rules={sellRules} logicOp={logicOpSell} setLogicOp={setLogicOpSell} />
                        </div>
                    </div>
                </div>

                <div className="px-8 py-6 border-t border-gray-100 bg-gray-50/50 flex flex-col md:flex-row justify-between items-center gap-4">
                    <div className="flex items-center gap-4 text-slate-400 bg-white px-4 py-2 rounded-2xl border border-gray-100">
                        <div className="flex items-center gap-1.5 border-r pr-4 border-gray-100">
                            <span className="w-2 h-2 rounded-full bg-green-500"></span>
                            <span className="text-[10px] font-black uppercase tracking-tighter text-slate-600">Buy: {buyRules.length}</span>
                        </div>
                        <div className="flex items-center gap-1.5">
                            <span className="w-2 h-2 rounded-full bg-red-500"></span>
                            <span className="text-[10px] font-black uppercase tracking-tighter text-slate-600">Sell: {sellRules.length}</span>
                        </div>
                    </div>
                    <div className="flex gap-3 w-full md:w-auto">
                        <button onClick={onClose} className="flex-1 md:flex-none px-8 py-3.5 rounded-2xl font-bold text-sm text-slate-500 hover:bg-gray-200 transition-all">Cancel</button>
                        <button onClick={handleDeploy} className="flex-1 md:flex-none bg-slate-900 hover:bg-black text-white px-10 py-3.5 rounded-2xl font-black text-sm shadow-xl shadow-slate-200 active:scale-95 transition-all flex items-center justify-center gap-2">
                            <Save className="w-4 h-4" /> Deploy to Terminal
                        </button>
                    </div>
                </div>
            </div>
        </div>
    );
};

export default StrategyModal;
