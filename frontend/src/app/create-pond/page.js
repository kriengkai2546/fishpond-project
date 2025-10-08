"use client"

import { useState } from "react"
import { createPond } from "../api/pond"
import { useRouter } from "next/navigation"

export default function CreatePondPage() {
  const [size, setSize] = useState('')
  const router = useRouter()

  const handleSubmit = async (e) => {
    e.preventDefault()
    try {
      await createPond({ size: Number(size) })
      router.push('/ponds')
    } catch (error) {
      alert("เกิดข้อผิดพลาดในการสร้างบ่อ");
    }
  }

  return (
    <div className="p-6 bg-[#FEFAE0] min-h-screen">
      <h2 className="text-2xl font-bold mb-4 text-[#D4A373]">สร้างบ่อ</h2>
      <form onSubmit={handleSubmit} className="space-y-4">
        <div>
          <label htmlFor="size" className="block text-[#D4A373] font-medium mb-1">
            หน่วย: ลูกบาศก์เมตร
          </label>
          <input
            id="size"
            type="number"
            placeholder="เช่น 100.5"
            step="0.1"
            value={size}
            onChange={(e) => setSize(e.target.value)}
            className="border p-2 rounded w-full"
            required
          />
        </div>

        <button
          type="submit"
          className="bg-[#D4A373] text-white px-4 py-2 rounded hover:bg-[#b87c3f] transition"
        >
          ✅ สร้างบ่อ
        </button>
      </form>
    </div>
  )
}
