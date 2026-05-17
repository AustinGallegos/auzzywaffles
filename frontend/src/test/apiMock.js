import { vi } from "vitest";
import api from "./api.js";

vi.mock("../api.js", () => ({ default: api }));

export const resetApiMock = () => {
  api.get.mockReset();
  api.post.mockReset();
  api.interceptors.request.use.mockReset();
  api.interceptors.request.eject.mockReset();
  api.interceptors.response.use.mockReset();
  api.interceptors.response.eject.mockReset();
};

export const mockGet = (response) => {
  api.get.mockResolvedValue(response);
};

export const mockGetOnce = (response) => {
  api.get.mockResolvedValueOnce(response);
};

export const mockGetError = (error) => {
  api.get.mockRejectedValue(error);
};

export const mockGetErrorOnce = (error) => {
  api.get.mockRejectedValueOnce(error);
};

export const mockGetImplementation = (impl) => {
  api.get.mockImplementation(impl);
};

export const mockPost = (response) => {
  api.post.mockResolvedValue(response);
};

export const mockPostOnce = (response) => {
  api.post.mockResolvedValueOnce(response);
};

export const mockPostError = (error) => {
  api.post.mockRejectedValue(error);
};

export const mockPostErrorOnce = (error) => {
  api.post.mockRejectedValueOnce(error);
};

export const mockPostImplementation = (impl) => {
  api.post.mockImplementation(impl);
};

export default api;
