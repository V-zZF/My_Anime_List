import type { Anime } from '../types';
import { posterUrl } from '../hooks/useAnime';
import { getRatingColor } from './RatingCircle';

interface AnimeCardProps {
  anime: Anime;
  onClick: (anime: Anime) => void;
  /** 由 SortableCard 置入，拖拽中时隐藏交互 */
  isDragging?: boolean;
}

export default function AnimeCard({ anime, onClick, isDragging }: AnimeCardProps) {
  return (
    <div
      className="bg-white rounded-card overflow-hidden shadow-card hover:shadow-card-hover
                 cursor-pointer group"
      onClick={(e) => {
        // 拖拽中不触发点击
        if (isDragging) {
          e.stopPropagation();
          return;
        }
        onClick(anime);
      }}
    >
      {/* 海报区 */}
      <div className="aspect-[2/3] bg-primary-100 relative overflow-hidden">
        {anime.poster ? (
          <img
            src={posterUrl(anime.poster)}
            alt={anime.title}
            className="w-full h-full object-cover transition-transform duration-300 group-hover:scale-105"
            loading="lazy"
          />
        ) : (
          <div className="w-full h-full flex items-center justify-center">
            <span className="text-5xl md:text-7xl opacity-25">🌸</span>
          </div>
        )}
        {/* 渐变遮罩 */}
        <div className="absolute inset-x-0 bottom-0 h-16 bg-gradient-to-t from-black/35 to-transparent pointer-events-none" />
      </div>

      {/* 信息区 */}
      <div className="p-4 md:p-6">
        <h3 className="font-semibold text-[13px] md:text-[15px] text-gray-900 line-clamp-2 leading-snug mb-1
                       min-h-[2.25rem] md:min-h-[2.75rem]">
          {anime.title}
        </h3>
        <div className="flex items-center justify-between">
          <span
            className="text-lg md:text-2xl font-bold tabular-nums"
            style={{ color: anime.rating > 0 ? getRatingColor(anime.rating) : '#C7C7CC' }}
          >
            {anime.rating > 0 ? <>{anime.rating}<span className="text-xs md:text-sm font-medium ml-0.5">分</span></> : '--'}
          </span>
          {anime.note && (
            <span className="text-xs md:text-sm text-apple-gray line-clamp-2 max-w-[55%]">
              {anime.note}
            </span>
          )}
        </div>
        {anime.watch_date && (
          <div className="mt-1.5 text-[11px] md:text-[13px] text-[#C7C7CC]">
            📅 {anime.watch_date}
          </div>
        )}
      </div>
    </div>
  );
}
