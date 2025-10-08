import axios from "axios"

const baseURL = 'http://localhost:8080'

export const fetchFishbyPondId = async (id) => {
  try {
    const response = await axios.get(`${baseURL}/pond/${id}/fish`);
    return response.data;
  } catch (error) {
    console.error("Error fetching fish data:", error);
    return [];
  }
};

export const createFish = async (pondId, fishData) => {
  try {
    const response = await axios.post(`${baseURL}/pond/${pondId}/fish`, fishData);
    return response.data;
  } catch (error) {
    console.error("Error creating fish:", error);
    return [];
  }
};

