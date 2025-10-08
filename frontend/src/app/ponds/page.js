"use client"

import { useRouter } from "next/navigation"
import HeaderTabs from "../components/HeaderTabs"

const { useState, useEffect } = require("react")
const { fetchPonds } = require("../api/pond")

const PondList = () => {
  const [ponds, setPonds] = useState([])
  const router = useRouter()

  useEffect(() => {
    const loadPonds = async () => {
      const data = await fetchPonds()
      setPonds(data)
    }

    loadPonds();
  },[])

  console.log(ponds)

  return (
    <div className="p-6 bg-[#CCD5AE] min-h-screen">
      <HeaderTabs />

    <h2 className="text-2xl font-semibold text-gray-800 text-center mb-4">รายการบ่อปลา</h2>

      <div className="mb-6">
        <button
          onClick={() => router.push("/")}
          className="bg-[#FEFAE0] text-gray-800 px-4 py-2 rounded-lg shadow hover:bg-[#E9EDC9] transition"
        >
          ⬅ ย้อนกลับ
        </button>
      </div>

    <ul className="grid grid-cols-1 md:grid-cols-2 gap-4">
      {ponds.map((pond) => (
        <li
          key={pond.pond_id}
          className="bg-[#FAEDCD] shadow-md rounded-xl p-6 transform transition-all hover:scale-105 hover:shadow-lg"
          onClick={() => {router.push(`/ponds/pond/${pond.pond_id}`)}}
        >
          <strong className="text-xl font-medium text-gray-700">บ่อปลา ID: {pond.pond_id}</strong>
          <br />
          <strong>ขนาดบ่อ: </strong>{pond.size} <br />
          <strong>สถานะ: </strong>{pond.status} <br />
          <strong>วันที่สร้าง: </strong>{new Date(pond.created_at).toLocaleString()} <br />
          <strong>รอบที่อยู่: </strong>{pond.round_id ? pond.round_id : "ไม่มีรอบ"}
        </li>
      ))}
    </ul>


    <button
    onClick={() => router.push("/create-pond")}
    className="fixed bottom-6 right-6 bg-[#D4A373] text-white px-6 py-3 rounded-full shadow-lg hover:bg-[#E9EDC9] transition"
    >
      ➕ สร้างบ่อใหม่
    </button>
  </div>


  )
}

export default PondList