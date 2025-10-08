import axios from "axios"

const baseURL = 'http://localhost:8080'

export const createTransaction = async (id, transactionData) => {
  try {
    const response = await axios.post(`${baseURL}/round/${id}/transaction`, transactionData)
    return response.data
  } catch (error) {
    console.error("Cannot create transaction", error)
  }
}

export const getTransactionByRoundId = async (id) => {
  try {
    const response = await axios.get(`${baseURL}/round/${id}/transaction`)
    return response.data
  } catch (error) {
    console.error("Cannot fetch transaction by round id", error)
  }
}
