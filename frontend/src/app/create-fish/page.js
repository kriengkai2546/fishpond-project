'use client'

import { useState } from 'react';
import { useParams, useRouter } from 'next/navigation'; // นำเข้า API ฟังก์ชันให้ถูกที่
import { createFish } from '../api/fish';

const CreateFishForm = () => {
  const [fishData, setFishData] = useState({
    specie: '',
    age: '',
    size: '',
    overallHealth: '',
  });

  const router = useRouter();
  const param = useParams()
  const pondId  = param.pond_id;

  const handleChange = (e) => {
    const { name, value } = e.target;
    setFishData((prevState) => ({
      ...prevState,
      [name]: value,
    }));
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    try {
      const newFish = await createFish(pondId, fishData);
      if (newFish) {
        router.push(`/ponds/pond/${pondId}`); // ไปหน้ารายละเอียดบ่อหลังสร้างสำเร็จ
      } else {
        alert('เกิดข้อผิดพลาดในการสร้างปลาใหม่');
      }
    } catch (error) {
      console.error('เกิดข้อผิดพลาด', error);
      alert('เกิดข้อผิดพลาดในการสร้างปลาใหม่');
    }
  };

  return (
    <div className="p-6 bg-[#CCD5AE] min-h-screen">
      <h2 className="text-2xl font-semibold text-gray-800 text-center mb-6">สร้างปลาใหม่</h2>

      <form onSubmit={handleSubmit} className="space-y-6">
        <div>
          <label htmlFor="specie" className="block text-gray-700 mb-1">สายพันธุ์ปลา:</label>
          <input
            id="specie"
            name="specie"
            type="text"
            value={fishData.specie}
            onChange={handleChange}
            className="w-full p-2 border rounded-lg"
            required
          />
        </div>

        <div>
          <label htmlFor="age" className="block text-gray-700 mb-1">อายุปลา (วัน):</label>
          <input
            id="age"
            name="age"
            type="number"
            value={fishData.age}
            onChange={handleChange}
            className="w-full p-2 border rounded-lg"
            required
          />
        </div>

        <div>
          <label htmlFor="size" className="block text-gray-700 mb-1">ขนาดปลา (กิโลกรัม):</label>
          <input
            id="size"
            name="size"
            type="number"
            value={fishData.size}
            onChange={handleChange}
            className="w-full p-2 border rounded-lg"
            required
          />
        </div>

        <div>
          <label htmlFor="overallHealth" className="block text-gray-700 mb-1">สภาพโดยรวม:</label>
          <input
            id="overallHealth"
            name="overallHealth"
            type="text"
            value={fishData.overallHealth}
            onChange={handleChange}
            className="w-full p-2 border rounded-lg"
            required
          />
        </div>

        <button
          type="submit"
          className="bg-[#D4A373] hover:bg-[#b87c3f] text-white px-6 py-3 rounded-full shadow-lg transition"
        >
          ✅ สร้างปลาใหม่
        </button>
      </form>
    </div>
  );
};

export default CreateFishForm;
