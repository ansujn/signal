import React, { useState } from 'react';
import StrategyModal from './components/StrategyModal';
import AlertTimeline from './components/AlertTimeline';
import StrategyDashboard from './components/StrategyDashboard';
import { Bell, Wallet, BarChart2, Zap, Settings, Plus } from 'lucide-react';

function App() {
  const [activeStrategyId, setActiveStrategyId] = useState(null);
  const [isModalOpen, setIsModalOpen] = useState(false);

  return (
    <div className="min-h-screen bg-[#f7f8fa] font-sans text-slate-800">
      {/* Top Navigation */}
      <nav className="bg-white border-b border-gray-200 h-16 px-6 flex items-center justify-between shadow-sm sticky top-0 z-40">
        <div className="flex items-center gap-8">
          <div className="flex items-center gap-2">
            <div className="bg-blue-600 text-white p-1.5 rounded-lg font-bold text-xl">
              AS
            </div>
            <span className="text-xl font-bold tracking-tight">AntiStra</span>
          </div>

          <div className="hidden md:flex items-center gap-6 text-sm font-medium text-slate-600">
            <a href="#" className="text-blue-600 border-b-2 border-blue-600 py-5">Signal</a>
            <a href="#" className="hover:text-slate-900 py-5">Price</a>
            <a href="#" className="hover:text-slate-900 py-5">OI Alert</a>
            <a href="#" className="hover:text-slate-900 py-5">Funding Rate</a>
          </div>
        </div>

        <div className="flex items-center gap-4">
          <button className="p-2 text-slate-500 hover:bg-slate-100 rounded-full">
            <Bell className="w-5 h-5" />
          </button>
          <button className="bg-blue-600 hover:bg-blue-700 text-white px-5 py-2 rounded-full text-sm font-medium transition-colors">
            Connect Wallet
          </button>
        </div>
      </nav>

      <main className="max-w-[1600px] mx-auto p-6 grid grid-cols-12 gap-6">
        {/* Main Content Area */}
        <div className="col-span-12 lg:col-span-9 space-y-6">

          {/* Action Bar */}
          <div className="flex justify-between items-center bg-white p-4 rounded-xl border border-gray-200 shadow-sm">
            <div className="flex gap-2">
              <span className="px-4 py-1.5 bg-blue-50 text-blue-600 rounded-full text-xs font-bold uppercase tracking-wider">
                Signal Monitoring
              </span>
              {activeStrategyId && (
                <span className="px-4 py-1.5 bg-green-50 text-green-600 rounded-full text-xs font-bold border border-green-100 flex items-center gap-2">
                  <span className="w-2 h-2 rounded-full bg-green-500 animate-pulse"></span>
                  Active: {activeStrategyId.substring(0, 8)}...
                </span>
              )}
            </div>
            <button
              onClick={() => setIsModalOpen(true)}
              className="flex items-center gap-2 bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-lg text-sm font-medium shadow-sm transition-all hover:shadow-md"
            >
              <Plus className="w-4 h-4" />
              Create Strategy
            </button>
          </div>

          {/* Dashboard Area */}
          <StrategyDashboard onSelectStrategy={setActiveStrategyId} />


        </div>

        {/* Right Sidebar: Alert Feed */}
        <aside className="col-span-12 lg:col-span-3">
          <div className="bg-white rounded-xl border border-gray-200 shadow-sm h-[calc(100vh-120px)] sticky top-24 overflow-hidden flex flex-col">
            <div className="p-4 border-b border-gray-100 flex justify-between items-center bg-gray-50/50">
              <h3 className="font-bold text-slate-800">Alerts</h3>
              <span className="text-xs text-blue-600 cursor-pointer font-medium hover:underline">Mark read</span>
            </div>
            <AlertTimeline />
          </div>
        </aside>
      </main>

      {/* Strategy Creation Modal */}
      {isModalOpen && (
        <StrategyModal
          onClose={() => setIsModalOpen(false)}
          onSuccess={(id) => {
            setActiveStrategyId(id);
            setIsModalOpen(false);
          }}
        />
      )}
    </div>
  );
}

export default App;
