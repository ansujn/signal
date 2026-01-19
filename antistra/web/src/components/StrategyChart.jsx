import React, { useEffect, useRef, useState } from 'react';
import axios from 'axios';
import { createChart, ColorType, CandlestickSeries, LineSeries } from 'lightweight-charts';
import * as indicators from 'technicalindicators';

const StrategyChart = ({ strategy, selectedSymbol, setSelectedSymbol }) => {
    const chartContainerRef = useRef();
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState(null);

    useEffect(() => {
        if (!strategy || !strategy.dag) return;

        // Determine initial symbol if not set
        if (!selectedSymbol) {
            let symbol = 'BTCUSDT';
            const rawNodes = strategy.dag.nodes || [];
            const nodes = Array.isArray(rawNodes) ? rawNodes : Object.values(rawNodes);
            const inputNode = nodes.find(n => n.type === 'INPUT');
            if (inputNode && inputNode.params && inputNode.params.symbol) {
                symbol = inputNode.params.symbol;
            }
            setSelectedSymbol(symbol);
            return;
        }

        const container = chartContainerRef.current;
        if (!container) return; // Wait for DOM

        const chart = createChart(container, {
            layout: {
                background: { type: ColorType.Solid, color: 'white' },
                textColor: 'black',
            },
            width: container.clientWidth,
            height: 400,
            grid: {
                vertLines: { color: '#f0f3fa' },
                horzLines: { color: '#f0f3fa' },
            },
            rightPriceScale: {
                borderColor: '#d1d4dc',
            },
            timeScale: {
                borderColor: '#d1d4dc',
                timeVisible: true,
                secondsVisible: false,
            },
        });

        const candleSeries = chart.addSeries(CandlestickSeries, {
            upColor: '#26a69a',
            downColor: '#ef5350',
            borderVisible: false,
            wickUpColor: '#26a69a',
            wickDownColor: '#ef5350',
        });

        const fetchAndRender = async () => {
            setLoading(true);
            setError(null);
            try {
                const symbol = selectedSymbol;
                const rawNodes = strategy.dag.nodes || [];
                const nodes = Array.isArray(rawNodes) ? rawNodes : Object.values(rawNodes);

                // 2. Fetch Market Data
                const res = await axios.get(`http://localhost:8080/market/bars?symbol=${symbol}&limit=200`);
                const bars = res.data || [];

                // Sort ascending by time (should be already, but ensure)
                bars.sort((a, b) => new Date(a.timestamp) - new Date(b.timestamp));

                // 3. Map to Chart Data
                const chartData = bars.map(b => ({
                    time: new Date(b.timestamp).getTime() / 1000,
                    open: b.open,
                    high: b.high,
                    low: b.low,
                    close: b.close,
                }));

                candleSeries.setData(chartData);

                // 4. Calculate Indicators locally if any
                const indicatorNodes = nodes.filter(n => n.type === 'INDICATOR');

                indicatorNodes.forEach((node, i) => {
                    const type = node.params.indicator;
                    const period = node.params.period || 14;
                    const inputs = bars.map(b => b.close); // Assume close price for simple indicators
                    let result = [];
                    let color = i % 2 === 0 ? '#2962FF' : '#FF6D00'; // Alternate colors

                    if (type === 'SMA') {
                        result = indicators.SMA.calculate({ period, values: inputs });
                    } else if (type === 'EMA') {
                        result = indicators.EMA.calculate({ period, values: inputs });
                    } else if (type === 'RSI') {
                        return;
                    }

                    if (result.length > 0) {
                        // Align result with time (result is shorter by period)
                        const offset = inputs.length - result.length;
                        const lineData = result.map((val, idx) => ({
                            time: chartData[idx + offset].time,
                            value: val,
                        }));

                        const lineSeries = chart.addSeries(LineSeries, {
                            color: color,
                            lineWidth: 2,
                            title: `${type}(${period})`,
                        });
                        lineSeries.setData(lineData);
                    }
                });

                chart.timeScale().fitContent();

                // 5. Fetch and Display Signals
                try {
                    const signalsRes = await axios.get(`http://localhost:8080/alerts?strategy_id=${strategy.id}`);
                    const allSignals = signalsRes.data || [];

                    // Filter signals by symbol
                    const signals = allSignals.filter(s => s.symbol === symbol);

                    if (signals.length > 0) {
                        // Create markers for signals
                        const markers = signals.map(sig => ({
                            time: new Date(sig.timestamp).getTime() / 1000,
                            position: sig.action === 'BUY' ? 'belowBar' : 'aboveBar',
                            color: sig.action === 'BUY' ? '#26a69a' : '#ef5350',
                            shape: sig.action === 'BUY' ? 'arrowUp' : 'arrowDown',
                            text: `${sig.action} ${sig.type === 'BACKTEST' ? '(BT)' : ''}`,
                        }));

                        candleSeries.setMarkers(markers);
                    }
                } catch (err) {
                    console.error('Failed to fetch signals for chart', err);
                }

                setLoading(false);

            } catch (err) {
                console.error(err);
                setError(err.message);
                setLoading(false);
            }
        };

        fetchAndRender();

        const handleResize = () => {
            chart.applyOptions({ width: container.clientWidth });
        };
        window.addEventListener('resize', handleResize);

        return () => {
            window.removeEventListener('resize', handleResize);
            chart.remove();
        };

    }, [strategy, selectedSymbol]);

    return (
        <div className="border border-gray-200 rounded-xl overflow-hidden bg-white">
            {loading && !error && <div className="p-10 text-center text-slate-400">Loading Chart Data...</div>}
            {error && <div className="p-10 text-center text-red-500">Error: {error}</div>}
            <div ref={chartContainerRef} className="w-full h-[400px]" />
            <div className="p-2 bg-slate-50 text-xs text-slate-400 text-center border-t border-gray-100">
                Visualizing recent ~200 bars + Indicator Overlays (SMA/EMA only)
            </div>
        </div>
    );
};

export default StrategyChart;
