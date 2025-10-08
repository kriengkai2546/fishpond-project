"use client"

import { useState } from "react"
import { createRound } from "../api/round";
import { useRouter } from "next/navigation";

export default function CreateRoundPage() {
  const [startDate, setStartDate] = useState("")
  const [endDate, setEndDate] = useState("")
  const router = useRouter();

  const handleSubmit = async (e) => {
    e.preventDefault();
    try {
      const response = await createRound({ start_date: startDate, end_date: endDate });
      router.push("/rounds");
    } catch (err) {
      alert("เกิดข้อผิดพลาดในการสร้างรอบ");
    }
  };

  return (
<div className="p-6 bg-[#FEFAE0] rounded-lg shadow-lg">
  <h2 className="text-2xl font-bold mb-4 text-[#D4A373] text-center">สร้างรอบใหม่</h2>
  <form onSubmit={handleSubmit} className="flex flex-col gap-4">
    <div>
      <label htmlFor="startDate" className="text-[#D4A373] text-sm">เลือกวันที่เริ่มต้น</label>
      <input
        id="startDate"
        type="date"
        value={startDate}
        onChange={(e) => setStartDate(e.target.value)}
        className="mt-2 p-2 rounded-lg border border-[#D4A373] bg-[#FEFAE0] focus:outline-none focus:ring-2 focus:ring-[#D4A373] transition"
      />
    </div>

    <div>
      <label htmlFor="endDate" className="text-[#D4A373] text-sm">เลือกวันที่สิ้นสุด</label>
      <input
        id="endDate"
        type="date"
        value={endDate}
        onChange={(e) => setEndDate(e.target.value)}
        className="mt-2 p-2 rounded-lg border border-[#D4A373] bg-[#FEFAE0] focus:outline-none focus:ring-2 focus:ring-[#D4A373] transition"
      />
    </div>

    <button
      type="submit"
      className="mt-4 bg-[#D4A373] text-white py-2 px-6 rounded-lg shadow-md hover:bg-[#E9EDC9] transition"
    >
      ✅ สร้างรอบ
    </button>
  </form>
</div>

  )
}