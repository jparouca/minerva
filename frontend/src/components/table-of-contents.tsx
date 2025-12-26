import { MenuItem } from "./ui/menu";
import { ScrollArea } from "./ui/scroll-area";

interface Item {
  label: string;
  page: number;
  subitems: Item[];
  originalIndex: number;
}

interface TableContentsProps {
  items: Item[];
  onItemClick: (index: number) => void;
}

interface ItemProps {
  item: Item;
  depth: number;
  onItemClick: (index: number) => void;
}

export const TableContentsMenu = ({ items, onItemClick }: TableContentsProps) => {
  return (
    <div className="py-2">
      <div className="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-3 border-b pb-1">
        <span className="text-center">Contents</span>
      </div>
      <ScrollArea className="h-96 pr-4">
        {items.length > 0 ? (
          items.map((item, index) => (
            <Item
              key={index}
              item={item}
              depth={0}
              onItemClick={onItemClick}
            />
          ))
        ) : (
          <MenuItem disabled className="text-sm text-muted-foreground">
            No table of contents available
          </MenuItem>
        )}
      </ScrollArea>
    </div>
  );
};

export const Item = ({ item, depth, onItemClick }: ItemProps) => {
  const indentClass = depth === 0 ? '' : depth === 1 ? 'pl-4' : 'pl-8';

  return (
    <div>
      <MenuItem
        className={`flex justify-between items-center ${indentClass} hover:bg-accent/50 cursor-pointer py-2.5`}
        onClick={() => onItemClick(item.originalIndex)}
      >
        <span className="text-sm flex-1 truncate">
          {item.label}
        </span>
        <span className="text-xs text-muted-foreground ml-4 tabular-nums">
          {item.page}
        </span>
      </MenuItem>

      {item.subitems && item.subitems.length > 0 && (
        <div>
          {item.subitems.map((subitem, index) => (
            <Item
              key={index}
              item={subitem}
              depth={depth + 1}
              onItemClick={onItemClick}
            />
          ))}
        </div>
      )}
    </div>
  );
};
