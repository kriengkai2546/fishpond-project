"use client";
import { useRouter } from "next/navigation";

const HeaderTabs = () => {
  const router = useRouter();

  return (
    <div className="bg-[#FEFAE0] p-4 rounded-xl shadow-md mb-6 flex justify-center space-x-4">
      <button
        onClick={() => router.push("/rounds")}
        className="bg-[#D4A373] hover:bg-[#CCD5AE] text-white font-semibold px-6 py-2 rounded-lg transition"
      >
        รอบทั้งหมด
      </button>
      <button
        onClick={() => router.push("/ponds")}
        className="bg-[#D4A373] hover:bg-[#CCD5AE] text-white font-semibold px-6 py-2 rounded-lg transition"
      >
        บ่อทั้งหมด
      </button>
    </div>
  );
};

export default HeaderTabs;
