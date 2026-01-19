import React, { useState } from 'react';
import axios from 'axios';
import { Play, CheckCircle, AlertCircle } from 'lucide-react';

const StrategyForm = ({ onSuccess }) => {
  const [name, setName] = useState('');
  const [dag, setDag] = useState(JSON.stringify({
    nodes: [
      { id: "1", type: "INPUT", params: { field: "price" } },
      { id: "2", type: "INDICATOR", inputs: ["1"], params: { indicator: "SMA", period: 10 } },
      { id: "3", type: "CONDITION", inputs: ["1", "2"], params: { operator: ">" } },
      { id: "4", type: "ACTION", inputs: ["3"], params: { side: "BUY" } }
    ],
    root: "4"
  }, null, 2));
  const [status, setStatus] = useState('idle'); // idle, loading, success, error
  const [msg, setMsg] = useState('');

  const handleSubmit = async (e) => {
    e.preventDefault();
    setStatus('loading');
    try {
      const parsedDag = JSON.parse(dag);
      const res = await axios.post('http://localhost:8080/strategies', {
        name,
        dag: parsedDag
      });
      setStatus('success');
      setMsg('Strategy Deployed Successfully');
      if (onSuccess) onSuccess(res.data.id);

      // Reset status after 3s
      setTimeout(() => { setStatus('idle'); setMsg(''); }, 3000);
    } catch (err) {
      setStatus('error');
      setMsg(err.response?.data?.error || err.message);
    }
  };

  return (
    <form onSubmit={handleSubmit} className="space-y-5">
      <div className="group">
        <label className="block text-xs font-medium text-slate-400 mb-1 ml-1">Strategy Name</label>
        <input
          type="text"
          placeholder="e.g. BTC SMA Crossover"
          value={name}
          onChange={e => setName(e.target.value)}
          className="w-full bg-slate-900/50 border border-slate-700 rounded-xl px-4 py-3 text-sm text-white placeholder-slate-600 focus:outline-none focus:ring-2 focus:ring-indigo-500/50 transition-all"
          required
        />
      </div>

      <div className="group">
        <label className="block text-xs font-medium text-slate-400 mb-1 ml-1">Configuration (JSON)</label>
        <div className="relative">
          <textarea
            value={dag}
            onChange={e => setDag(e.target.value)}
            className="w-full h-64 bg-slate-900/50 border border-slate-700 rounded-xl p-4 font-mono text-xs text-indigo-300 focus:outline-none focus:ring-2 focus:ring-indigo-500/50 transition-all resize-none shadow-inner"
            spellCheck="false"
          />
          <div className="absolute top-2 right-2 text-[10px] text-slate-600 bg-slate-800 px-2 py-0.5 rounded">JSON</div>
        </div>
      </div>

      {status === 'error' && (
        <div className="flex items-center gap-2 text-red-400 text-sm bg-red-500/10 p-3 rounded-lg border border-red-500/20">
          <AlertCircle className="w-4 h-4" />
          {msg}
        </div>
      )}

      {status === 'success' && (
        <div className="flex items-center gap-2 text-emerald-400 text-sm bg-emerald-500/10 p-3 rounded-lg border border-emerald-500/20">
          <CheckCircle className="w-4 h-4" />
          {msg}
        </div>
      )}

      <button
        type="submit"
        disabled={status === 'loading'}
        className={`w-full py-3 rounded-xl font-medium text-sm flex items-center justify-center gap-2 transition-all shadow-lg shadow-indigo-500/20
          ${status === 'loading'
            ? 'bg-slate-700 text-slate-400 cursor-not-allowed'
            : 'bg-indigo-600 hover:bg-indigo-500 text-white hover:scale-[1.02] active:scale-[0.98]'}`}
      >
        {status === 'loading' ? 'Deploying...' : <><Play className="w-4 h-4" /> Deploy Strategy</>}
      </button>
    </form>
  );
};

export default StrategyForm;
