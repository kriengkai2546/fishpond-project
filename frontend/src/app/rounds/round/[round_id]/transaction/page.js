'use client'

import { useState, useEffect } from "react"
import { useRouter, useParams } from "next/navigation"
import { createTransaction, getTransactionByRoundId } from "@/app/api/transaction"

export default function CreateTransactionPage() {
  const [totalIncome, setTotalIncome] = useState(0)
  const [totalExpense, setTotalExpense] = useState(0)
  const [transactionType, setTransactionType] = useState('')
  const [amount, setAmount] = useState('')
  const [description, setDescription] = useState('')
  const [date, setDate] = useState('')
  const [category, setCategory] = useState('')
  const [transactions, setTransactions] = useState([])

  const router = useRouter()
  const params = useParams()
  const id = params.round_id

  useEffect(() => {
    fetchTransactions()
  }, [])

  const fetchTransactions = async () => {
    try {
      const data = await getTransactionByRoundId(id)
      setTransactions(data || [])
  
      // คำนวณยอดรวมรายรับ รายจ่าย
      let income = 0
      let expense = 0
      data?.forEach((txn) => {
        if (txn.type === 'income') {
          income += txn.amount
        } else if (txn.type === 'expense') {
          expense += txn.amount
        }
      })
      setTotalIncome(income)
      setTotalExpense(expense)
  
    } catch (error) {
      console.error("ไม่สามารถโหลดข้อมูล transaction ได้", error)
    }
  }
  

  

  const handleSubmit = async (e) => {
    e.preventDefault()
    try {
      await createTransaction(id, {
        type: transactionType,
        amount: Number(amount),
        description: description,
        date: date,
        category: category
      })
      await fetchTransactions()
      setTransactionType('')
      setAmount('')
      setDescription('')
      setDate('')
      setCategory('')
    } catch (error) {
      alert("เกิดข้อผิดพลาดในการสร้างรายการรายรับ/รายจ่าย")
    }
  }

  return (
    <div className="p-6 bg-[#FEFAE0] min-h-screen">

      <button
        onClick={() => router.push(`/rounds/round/${id}`)}
        className="bg-[#FEFAE0] text-gray-800 px-4 py-2 rounded-lg shadow hover:bg-[#E9EDC9] transition"
      >
        ⬅ ย้อนกลับ
      </button>


      <h2 className="text-2xl font-bold mb-4 text-[#D4A373]">สร้างรายรับ/รายจ่าย</h2>

      

      {/* ฟอร์ม */}
      <form onSubmit={handleSubmit} className="space-y-4">
        {/* ประเภท */}
        <div>
          <label htmlFor="transactionType" className="block text-[#D4A373] font-medium mb-1">
            ประเภท
          </label>
          <select
            id="transactionType"
            value={transactionType}
            onChange={(e) => setTransactionType(e.target.value)}
            className="border p-2 rounded w-full"
            required
          >
            <option value="">เลือกประเภท</option>
            <option value="income">รายรับ</option>
            <option value="expense">รายจ่าย</option>
          </select>
        </div>

        {/* จำนวนเงิน */}
        <div>
          <label htmlFor="amount" className="block text-[#D4A373] font-medium mb-1">
            จำนวนเงิน
          </label>
          <input
            id="amount"
            type="number"
            placeholder="เช่น 500"
            value={amount}
            onChange={(e) => setAmount(e.target.value)}
            className="border p-2 rounded w-full"
            required
          />
        </div>

        {/* หมวดหมู่ */}
        <div>
          <label htmlFor="category" className="block text-[#D4A373] font-medium mb-1">
            หมวดหมู่
          </label>
          <input
            id="category"
            type="text"
            placeholder="ระบุหมวดหมู่ (เช่น ค่าใช้จ่าย, รายรับจากงาน)"
            value={category}
            onChange={(e) => setCategory(e.target.value)}
            className="border p-2 rounded w-full"
            required
          />
        </div>

        {/* คำอธิบาย */}
        <div>
          <label htmlFor="description" className="block text-[#D4A373] font-medium mb-1">
            คำอธิบาย
          </label>
          <input
            id="description"
            type="text"
            placeholder="ระบุรายละเอียด"
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            className="border p-2 rounded w-full"
            required
          />
        </div>

        {/* วันที่ */}
        <div>
          <label htmlFor="date" className="block text-[#D4A373] font-medium mb-1">
            วันที่
          </label>
          <input
            id="date"
            type="date"
            value={date}
            onChange={(e) => setDate(e.target.value)}
            className="border p-2 rounded w-full"
            required
          />
        </div>

        <button
          type="submit"
          className="bg-[#D4A373] text-white px-4 py-2 rounded hover:bg-[#b87c3f] transition"
        >
          ✅ สร้างรายการ
        </button>
      </form>

      

      {/* แสดงรายการ transaction */}
      <div className="mt-10">
        <h3 className="text-xl font-semibold text-[#D4A373] mb-4">📋 รายการรายรับ/รายจ่าย</h3>

        <div className="mb-6 p-4 bg-[#E9EDC9] rounded shadow">
        <p className="text-green-700 font-semibold">💵 รายรับรวม: {totalIncome.toLocaleString()} บาท</p>
        <p className="text-red-700 font-semibold">💸 รายจ่ายรวม: {totalExpense.toLocaleString()} บาท</p>
        <p className={`font-bold ${totalIncome - totalExpense >= 0 ? 'text-green-600' : 'text-red-600'}`}>
          {totalIncome - totalExpense >= 0 ? 'กำไรสุทธิ' : 'ขาดทุนสุทธิ'}: {(totalIncome - totalExpense).toLocaleString()} บาท
        </p>
      </div>
        {transactions.length === 0 ? (
          <p className="text-gray-500">ยังไม่มีข้อมูล</p>
        ) : (
          <ul className="space-y-4">
            {transactions.map((txn) => (
              <li
                key={txn.transaction_id}
                className={`border p-4 rounded shadow ${
                  txn.type === 'income' ? 'bg-green-100' : 'bg-red-100'
                }`}
              >
                <p><strong>ประเภท:</strong> {txn.type === 'income' ? 'รายรับ' : 'รายจ่าย'}</p>
                <p><strong>จำนวนเงิน:</strong> {txn.amount} บาท</p>
                <p><strong>หมวดหมู่:</strong> {txn.category}</p>
                <p><strong>รายละเอียด:</strong> {txn.description}</p>
                <p><strong>วันที่:</strong> {new Date(txn.date).toLocaleDateString('th-TH')}</p>
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  )
}
