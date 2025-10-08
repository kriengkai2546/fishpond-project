import axios from "axios";

const baseURL = 'http://localhost:8080'

export const fetchRounds = async () => {
  try {
    const response = await axios.get(`${baseURL}/round`)
    return response.data
  } catch (error) {
    console.error("Error fetching rounds", error)
    return [];
  }
}

export const fetchRoundById = async (id) => {
  try{
    const response = await axios.get(`${baseURL}/round/${id}`)
    return response.data
  } catch (err) {
    console.error("Error fetch round by id",err)
  }
}

export const createRound = async (roundData) => {
  try{
    const response = await axios.post(`${baseURL}/round`,roundData)
    return response.data
  } catch (err) {
    console.error("Error create round", err)
  }
}

export const deleteRound = async (id) => {
  try {
    const response = await axios.delete(`${baseURL}/round/${id}`);
    return response.data;
  } catch (err) {
    console.error("Error deleting round:", err);
  }
};

