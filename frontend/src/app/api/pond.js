import axios from "axios"

const baseURL = 'http://localhost:8080'

export const fetchPonds = async () => {
  try {
    const response = await axios.get(`${baseURL}/pond`)
    return response.data
  } catch (error) {
    console.error("Error fetching ponds",error)
    return [];
  }
}

export const fetchPondById = async (id) => {
  try {
    const response = await axios.get(`${baseURL}/pond/${id}`)
    return response.data
  } catch (error) {
    console.error("Error fetching pond by id",error)
    return [];
  }
}

export const createPond = async (pondData) => {
  try {
    const response = await axios.post(`${baseURL}/pond`,pondData)
    return response.data
  } catch (error) {
    console.error("Error Create ponds",error);
  }
}

export const editPondByRoundId = async (pondId, roundId) => {
  try {
    const response = await axios.put(`${baseURL}/pond/${pondId}/edit-round`, { roundId });
    return response.data; 
  } catch (error) {
    console.error("Error editing pond by round ID:", error);
  }
}

export const deletePondById = async (pondId) => {
  try {
    const response = await axios.delete(`${baseURL}/pond/${pondId}`);
    return response.data;
  } catch (error) {
    console.error("Error deleting pond by ID:", error);
  }
};

