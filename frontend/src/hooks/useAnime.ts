import { useState, useCallback } from 'react';
import type { Anime, AnimeInput, ApiResponse } from '../types';

const API_BASE = '/api';

// 通用 fetch 封装
export async function request<T>(url: string, options?: RequestInit): Promise<T> {
  const res = await fetch(url, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  });
  const json: ApiResponse<T> = await res.json();
  if (!json.ok) {
    throw new Error(json.error || '请求失败');
  }
  return json.data as T;
}

// 自定义 Hook：管理番剧列表
export function useAnime() {
  const [animeList, setAnimeList] = useState<Anime[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // 获取番剧列表（不传 category 则获取全部）
  const fetchList = useCallback(async (category?: string) => {
    setLoading(true);
    setError(null);
    try {
      const url = category
        ? `${API_BASE}/anime?category=${category}`
        : `${API_BASE}/anime`;
      const data = await request<Anime[]>(url);
      setAnimeList(data);
    } catch (e) {
      setError(e instanceof Error ? e.message : '获取列表失败');
    } finally {
      setLoading(false);
    }
  }, []);

  // 创建番剧
  const create = useCallback(async (input: AnimeInput): Promise<Anime> => {
    const data = await request<Anime>(`${API_BASE}/anime`, {
      method: 'POST',
      body: JSON.stringify(input),
    });
    // 后端返回完整对象（含计算好的 positions），加入本地 state
    setAnimeList(prev => [...prev, data]);
    return data;
  }, []);

  // 更新番剧
  const update = useCallback(async (id: number, input: Partial<AnimeInput>): Promise<Anime> => {
    const data = await request<Anime>(`${API_BASE}/anime/${id}`, {
      method: 'PUT',
      body: JSON.stringify(input),
    });
    setAnimeList(prev => prev.map(a => a.id === id ? data : a));
    return data;
  }, []);

  // 删除番剧
  const remove = useCallback(async (id: number): Promise<void> => {
    await request<null>(`${API_BASE}/anime/${id}`, {
      method: 'DELETE',
    });
    setAnimeList(prev => prev.filter(a => a.id !== id));
  }, []);

  // 批量更新排序
  const reorder = useCallback(async (scope: string, items: { id: number; position: number }[]) => {
    await request<null>(`${API_BASE}/anime/reorder`, {
      method: 'PUT',
      body: JSON.stringify({ scope, items }),
    });
  }, []);

  // 上传海报
  const uploadPoster = useCallback(async (file: File): Promise<string> => {
    const formData = new FormData();
    formData.append('poster', file);
    const res = await fetch(`${API_BASE}/upload`, {
      method: 'POST',
      body: formData,
    });
    const json: ApiResponse<{ filename: string }> = await res.json();
    if (!json.ok) {
      throw new Error(json.error || '上传失败');
    }
    return json.data!.filename;
  }, []);

  return {
    animeList, setAnimeList, loading, error,
    fetchList, create, update, remove, reorder, uploadPoster,
  };
}

// 获取海报图片 URL
export function posterUrl(filename: string): string {
  if (!filename) return '';
  return `${API_BASE}/posters/${filename}`;
}
