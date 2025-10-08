"use client";
import React, { useEffect, useState } from "react";
import axios from "axios";
import { fetchRounds } from "../api/round";
import { useRouter } from "next/navigation";
import HeaderTabs from "../components/HeaderTabs";

export const formatDate = (isoDate) => {
  const date = new Date(isoDate);
  return date.toLocaleDateString("th-TH", {
    year: "numeric",
    month: "long",
    day: "numeric",
  });
};

const RoundList = () => {
  const router = useRouter();
  const [rounds, setRounds] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const loadRound = async () => {
      setLoading(true);
      const data = await fetchRounds();
      setRounds(data);
      setLoading(false);
    };

    loadRound();
  }, []);

  if (loading) return <p>กำลังโหลดข้อมูลรอบ...</p>;

  return (
    <div className="p-6 bg-[#D4A373] min-h-screen">

    <HeaderTabs />

    <h2 className="text-2xl font-semibold text-gray-800 text-center mb-4">รายการรอบทั้งหมด</h2>

      <div className="mb-6">
        <button
          onClick={() => router.push("/")}
          className="bg-[#FEFAE0] text-gray-800 px-4 py-2 rounded-lg shadow hover:bg-[#E9EDC9] transition"
        >
          ⬅ ย้อนกลับ
        </button>
      </div>

  <ul className="grid grid-cols-1 md:grid-cols-2 gap-4">
    {rounds.map((round) => (
      <li
        key={round.round_id}
        className="bg-[#FAEDCD] shadow-md rounded-xl p-6 transform transition-all hover:scale-105 hover:shadow-lg"
        onClick={() => router.push(`rounds/round/${round.round_id}`)} 
      >
        <strong className="text-xl font-medium text-gray-700">รอบที่ {round.round_id}</strong>
        <br />
        เริ่ม: {formatDate(round.start_date)} <br />
        สิ้นสุด: {formatDate(round.end_date)}
      </li>
    ))}
  </ul>

  <button
    onClick={() => router.push("/create-round")}
    className="fixed bottom-6 right-6 bg-[#CCD5AE] text-white px-6 py-3 rounded-full shadow-lg hover:bg-[#E9EDC9] transition"
  >
    ➕ สร้างรอบใหม่
  </button>
</div>

  );
};

export default RoundList;
