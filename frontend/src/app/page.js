'use client';
import { useRouter } from "next/navigation";

export default function Home() {
  const router = useRouter();

  return (
    <div className="min-h-screen bg-gradient-to-r from-gray-100 to-gray-200 flex items-center justify-center">
      <div className="bg-white p-10 rounded-2xl shadow-xl max-w-md w-full text-center transition-transform hover:scale-105 duration-300">
        <h1 className="text-2xl font-semibold text-gray-800 mb-4">ยินดีต้อนรับเข้าสู่ระบบ<br />จัดการบ่อปลา</h1>
        <button
          onClick={() => router.push('/rounds')}
          className="bg-blue-600 text-white px-6 py-2 rounded-lg hover:bg-blue-700 transition-colors duration-200"
        >
          เข้าสู่ระบบ
        </button>
      </div>
    </div>
  );
}
