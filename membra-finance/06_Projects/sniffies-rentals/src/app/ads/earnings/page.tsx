"use client";

import { useState, useEffect } from "react";
import Link from "next/link";
import { ArrowLeft, DollarSign, TrendingUp, Calendar, CheckCircle, Clock } from "lucide-react";
import { membraAPI } from "@/lib/api";

export default function EarningsPage() {
  const [earnings, setEarnings] = useState(142);
  const [pending, setPending] = useState(58);
  const [payouts, setPayouts] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    async function load() {
      try {
        const data = await membraAPI.listPayouts();
        setPayouts(data.slice(0, 5));
      } catch (e) {}
      setLoading(false);
    }
    load();
  }, []);

  const demoPayouts = [
    { id: "po1", amount: 45, status: "released", date: "2026-05-12", source: "Joe's Pizza — Window" },
    { id: "po2", amount: 38, status: "released", date: "2026-05-11", source: "Local Gym — Car" },
    { id: "po3", amount: 35, status: "pending", date: "2026-05-13", source: "Joe's Pizza — Wear" },
    { id: "po4", amount: 24, status: "released", date: "2026-05-10", source: "Coffee Shop — Window" },
  ];

  const allPayouts = payouts.length > 0 ? payouts : demoPayouts;

  return (
    <div className="flex min-h-full flex-col bg-[#080A0D]">
      <header className="sticky top-0 z-50 flex h-14 items-center gap-3 border-b border-[#2A3038] bg-[#080A0D]/80 px-4 backdrop-blur-md">
        <Link href="/ads/owner" className="flex h-8 w-8 items-center justify-center rounded-full bg-[#121820]">
          <ArrowLeft className="h-4 w-4 text-[#9DA6B2]" />
        </Link>
        <h1 className="text-base font-bold text-[#F7F4EF]">Earnings</h1>
      </header>

      <main className="flex-1 px-4 py-6">
        {/* Summary */}
        <div className="grid grid-cols-2 gap-3 mb-6">
          <div className="rounded-xl border border-[#2A3038] bg-[#121820] p-4">
            <div className="flex items-center gap-2 mb-1">
              <DollarSign className="h-4 w-4 text-[#D6A85C]" />
              <span className="text-xs text-[#9DA6B2]">Total earned</span>
            </div>
            <p className="text-2xl font-bold text-[#D6A85C]">${earnings}</p>
          </div>
          <div className="rounded-xl border border-[#2A3038] bg-[#121820] p-4">
            <div className="flex items-center gap-2 mb-1">
              <Clock className="h-4 w-4 text-orange-400" />
              <span className="text-xs text-[#9DA6B2]">Pending</span>
            </div>
            <p className="text-2xl font-bold text-orange-400">${pending}</p>
          </div>
        </div>

        {/* Trend */}
        <div className="rounded-xl border border-[#2A3038] bg-[#121820] p-4 mb-6">
          <div className="flex items-center justify-between mb-2">
            <span className="text-xs font-semibold text-[#9DA6B2]">This week</span>
            <span className="flex items-center gap-1 text-xs text-[#27D17F]">
              <TrendingUp className="h-3 w-3" /> +12%
            </span>
          </div>
          <div className="flex items-end gap-1 h-16">
            {[30, 45, 38, 52, 48, 65, 58].map((h, i) => (
              <div
                key={i}
                className="flex-1 rounded-sm bg-orange-500/20"
                style={{ height: `${(h / 70) * 100}%` }}
              />
            ))}
          </div>
          <div className="flex justify-between mt-1">
            {["M", "T", "W", "T", "F", "S", "S"].map((d) => (
              <span key={d} className="flex-1 text-center text-[10px] text-[#9DA6B2]">{d}</span>
            ))}
          </div>
        </div>

        {/* Payouts list */}
        <h2 className="text-xs font-bold uppercase tracking-wider text-[#9DA6B2] mb-3">Recent payouts</h2>
        <div className="space-y-3">
          {allPayouts.map((p) => (
            <div key={p.id} className="flex items-center justify-between rounded-xl border border-[#2A3038] bg-[#121820] p-4">
              <div className="flex items-center gap-3">
                <div className={`flex h-8 w-8 items-center justify-center rounded-full ${p.status === "released" ? "bg-[#27D17F]/10" : "bg-orange-500/10"}`}>
                  {p.status === "released" ? (
                    <CheckCircle className="h-4 w-4 text-[#27D17F]" />
                  ) : (
                    <Clock className="h-4 w-4 text-orange-400" />
                  )}
                </div>
                <div>
                  <p className="text-sm font-semibold text-[#F7F4EF]">{p.source || "Campaign payout"}</p>
                  <p className="text-[10px] text-[#9DA6B2]">{p.date || p.created_at?.slice(0, 10)}</p>
                </div>
              </div>
              <span className={`text-sm font-bold ${p.status === "released" ? "text-[#D6A85C]" : "text-orange-400"}`}>
                ${p.amount || (p.amount_cents / 100).toFixed(0)}
              </span>
            </div>
          ))}
        </div>
      </main>
    </div>
  );
}
