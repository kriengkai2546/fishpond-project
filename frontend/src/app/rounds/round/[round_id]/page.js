"use client";

import React, { useEffect, useState } from "react";
import { useParams } from "next/navigation";
import { deleteRound, fetchRoundById } from "@/app/api/round";
import { fetchPonds } from "@/app/api/pond";
import { useRouter } from "next/navigation";
import { editPondByRoundId } from "@/app/api/pond";  // import ฟังก์ชันการเรียก API

// ฟังก์ชัน format วันที่แบบไทย
const formatDate = (isoDate) => {
  const date = new Date(isoDate);
  return date.toLocaleDateString("th-TH", {
    year: "numeric",
    month: "long",
    day: "numeric",
  });
};

const RoundDetailPage = () => {
  const params = useParams();
  const round_id = params.round_id;
  const router = useRouter();

  const [round, setRound] = useState(null);
  const [loading, setLoading] = useState(true);
  const [ponds, setPonds] = useState([]);

  useEffect(() => {
    const loadRound = async () => {
      try {
        const data = await fetchRoundById(round_id);
        setRound(data);
      } catch (err) {
        console.error("Error loading round:", err);
      } finally {
        setLoading(false);
      }
    };

    const loadPonds = async () => {
      const data = await fetchPonds();
      setPonds(data);
    };

    if (round_id) {
      loadRound();
      loadPonds();
    }
  }, [round_id]);

  if (loading) return (
    <div className="flex items-center justify-center min-h-screen bg-[#FEFAE0]">
      <div className="text-lg">⏳ กำลังโหลดข้อมูล...</div>
    </div>
  );

  if (!round) return (
    <div className="flex items-center justify-center min-h-screen bg-[#FEFAE0]">
      <div className="text-lg text-red-600">❌ ไม่พบข้อมูลรอบนี้</div>
    </div>
  );

  // ฟังก์ชันการเปลี่ยนแปลงสถานะการติ๊ก
  const handlePondCheckboxChange = async (pondId, isChecked) => {
    try {
      const newRoundId = isChecked ? round.round_id : null;  // ถ้าติ๊กเลือก ให้ใช้ round_id
      const updatedPond = await editPondByRoundId(pondId, newRoundId);  // เรียก API
      setPonds((prevPonds) =>
        prevPonds.map((pond) =>
          pond.pond_id === pondId ? { ...pond, round_id: updatedPond.round_id } : pond
        )
      );
    } catch (err) {
      console.error("Error updating pond:", err);
    }
  };

  const handleDeleteRound = async () => {
    const confirmDelete = window.confirm("คุณแน่ใจหรือไม่ว่าต้องการลบรอบนี้?");
    if (!confirmDelete) return;
  
    try {
      await deleteRound(round.round_id);
      router.push("/rounds");
    } catch (err) {
      console.error("Error deleting round:", err);
      alert("เกิดข้อผิดพลาดในการลบรอบ");
    }
  };

  return (
    <div className="flex items-center justify-center min-h-screen bg-[#FAEDCD] p-6">
      {/* กลุ่มปุ่มด้านบนซ้าย */}
      <div className="absolute top-6 left-6 flex gap-4">
        <button
          onClick={() => router.push("/rounds")}
          className="bg-[#FEFAE0] text-gray-800 px-4 py-2 rounded-lg shadow hover:bg-[#E9EDC9] transition"
        >
          ⬅ ย้อนกลับ
        </button>

        {/* ปุ่มไปหน้ารายรับ/รายจ่าย */}
        <button
          onClick={() => router.push(`/rounds/round/${round.round_id}/transaction`)}
          className="bg-[#FEFAE0] text-gray-800 px-4 py-2 rounded-lg shadow hover:bg-[#E9EDC9] transition"
        >
          💵 รายรับ/รายจ่าย
        </button>

        <button
          onClick={handleDeleteRound}
          className="bg-red-500 text-white px-4 py-2 rounded-lg shadow hover:bg-red-600 transition"
        >
          🗑️ ลบรอบ
        </button>
      </div>

      <div className="bg-white shadow-md rounded-lg p-8 max-w-md w-full text-center">
        <h1 className="text-2xl font-bold mb-4 text-gray-800">
          รายละเอียดรอบที่ {round.round_id}
        </h1>
        <p className="mb-2">📅 <span className="font-medium">วันที่เริ่ม:</span> {formatDate(round.start_date)}</p>
        <p className="mb-4">📅 <span className="font-medium">วันที่สิ้นสุด:</span> {formatDate(round.end_date)}</p>

        <h2 className="text-xl font-semibold mt-6 mb-2 text-gray-800">ข้อมูลบ่อ</h2>
        {ponds.length > 0 ? (
          <ul className="list-disc list-inside text-left">
            {ponds.map((pond) => (
              <li
                key={pond.pond_id}
                className="bg-[#FAEDCD] shadow-md rounded-lg p-4 mb-4 transform transition-all hover:scale-105 hover:shadow-lg"
              >
                <strong className="text-lg font-medium text-gray-700">บ่อปลา ID: {pond.pond_id}</strong>
                <br />
                <strong>ขนาดบ่อ: </strong>{pond.size} <br />
                <strong>สถานะ: </strong>{pond.status} <br />
                <strong>วันที่สร้าง: </strong>
                {new Date(pond.created_at).toLocaleDateString("th-TH", {
                  year: "numeric",
                  month: "long",
                  day: "numeric",
                })} <br />
                <strong>รอบที่อยู่: </strong>{pond.round_id ? pond.round_id : "ไม่มีรอบ"} <br />
                
                {/* ช่องติ๊กเลือก */}
                <div>
                  <input
                    type="checkbox"
                    checked={pond.round_id === round.round_id}
                    onChange={(e) => handlePondCheckboxChange(pond.pond_id, e.target.checked)}
                  />
                  <label className="ml-2">เลือกบ่อ</label>
                </div>
              </li>
            ))}
          </ul>
        ) : (
          <p>ไม่มีข้อมูลบ่อ</p>
        )}
      </div>
    </div>
  );
};

export default RoundDetailPage;
