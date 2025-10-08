"use client";

import { fetchPondById } from "@/app/api/pond";
import { fetchFishbyPondId } from "@/app/api/fish"; 
import { useRouter, useParams } from "next/navigation";
import { useState, useEffect } from "react";
import { deletePondById } from "@/app/api/pond"; // import ฟังก์ชัน deletePondById

const PondDetailPage = () => {
  const param = useParams();
  const pond_id = param.pond_id;
  const [pond, setPond] = useState(null);
  const [fishes, setFishes] = useState([]); // สร้าง state สำหรับเก็บข้อมูลปลา
  const [loading, setLoading] = useState(true);
  const router = useRouter();

  useEffect(() => {
    const loadPond = async () => {
      try {
        const pondData = await fetchPondById(pond_id);
        setPond(pondData);

        // เรียกใช้ fetchFishbyPondId เพื่อดึงข้อมูลปลา
        const fishData = await fetchFishbyPondId(pond_id);
        setFishes(fishData);
      } catch (error) {
        console.error("Error fetching pond details or fish:", error);
      } finally {
        setLoading(false);
      }
    };

    if (pond_id) {
      loadPond();
    }
  }, [pond_id]);

  const handleDeletePond = async () => {
    try {
      await deletePondById(pond_id);
      router.push("/ponds"); // หลังจากลบเสร็จจะไปที่หน้ารายการบ่อ
    } catch (error) {
      console.error("Error deleting pond:", error);
    }
  };

  if (loading)
    return (
      <div className="flex items-center justify-center min-h-screen bg-[#FEFAE0]">
        <div className="text-lg">⏳ กำลังโหลดข้อมูล...</div>
      </div>
    );

  if (!pond)
    return (
      <div className="flex items-center justify-center min-h-screen bg-[#FEFAE0]">
        <div className="text-lg text-red-600">❌ ไม่พบข้อมูลบ่อปลานี้</div>
      </div>
    );

  return (
    <div className="p-6 bg-[#CCD5AE] min-h-screen">
      <div className="mb-6">
        <button
          onClick={() => router.push("/ponds")}
          className="bg-[#FEFAE0] text-gray-800 px-4 py-2 rounded-lg shadow hover:bg-[#E9EDC9] transition"
        >
          ⬅ ย้อนกลับ
        </button>
      </div>

      <div className="bg-white shadow-md rounded-lg p-8 max-w-lg w-full mx-auto">
        <h1 className="text-2xl font-bold text-gray-800 mb-4">
          รายละเอียดบ่อปลา ID: {pond.pond_id}
        </h1>

        <p className="mb-2">
          <strong>ขนาดบ่อ:</strong> {pond.size}
        </p>
        <p className="mb-2">
          <strong>สถานะ:</strong> {pond.status}
        </p>
        <p className="mb-2">
          <strong>วันที่สร้าง:</strong> {new Date(pond.created_at).toLocaleString()}
        </p>
        <p className="mb-2">
          <strong>รอบที่อยู่:</strong> {pond.round_id ? pond.round_id : "ไม่มีรอบ"}
        </p>
      </div>

      {/* แสดงข้อมูลปลาที่อยู่ในบ่อ */}
      <div className="mt-8">
        <h2 className="text-xl font-semibold text-gray-800 mb-4">ปลาที่อยู่ในบ่อ</h2>
        {fishes.length > 0 ? (
          <ul className="space-y-4">
            {fishes.map((fish) => (
              <li
                key={fish.fish_id}
                className="bg-[#FAEDCD] shadow-md rounded-xl p-4"
              >
                <strong className="text-lg">ID ปลา: {fish.fish_id}</strong>
                <p><strong>สายพันธุ์:</strong> {fish.specie}</p>
                <p><strong>อายุ:</strong> {fish.age} ปี</p>
                <p><strong>ขนาด:</strong> {fish.size} ซม.</p>
                <p><strong>สุขภาพโดยรวม:</strong> {fish.overall_health}</p>
              </li>
            ))}
          </ul>
        ) : (
          <p>ไม่มีปลาที่อยู่ในบ่อนี้</p>
        )}
      </div>

      {/* ปุ่มลบบ่อ */}
      <div className="mt-8 text-center">
        <button
          onClick={handleDeletePond}
          className="bg-red-600 text-white px-6 py-3 rounded-full shadow-lg hover:bg-red-500 transition"
        >
          🗑️ ลบบ่อปลานี้
        </button>
      </div>

      <button
        onClick={() => router.push(`/ponds/pond/${pond.pond_id}/create-fish`)}
        className="fixed bottom-6 right-6 bg-[#D4A373] text-white px-6 py-3 rounded-full shadow-lg hover:bg-[#E9EDC9] transition"
        >
          ➕ เพิ่มปลาลงในบ่อ
      </button>
    </div>
  );
};

export default PondDetailPage;
