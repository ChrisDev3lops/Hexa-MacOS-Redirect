import { useCallback, useEffect, useState } from "react";
import { Invoke } from "../Bridge/Bridge";
import { Project } from "../Services/ProjectStore";
import type { ShopSection } from "../../Types/Shop";

const RefreshInterval = 60000;

export interface ItemShop {
  Status: "loading" | "ok" | "error";
  Sections: ShopSection[];
  RotationDate: string;
  Reload: () => void;
}

export function UseItemShop(): ItemShop {
  const [Status, SetStatus] = useState<"loading" | "ok" | "error">("loading");
  const [Sections, SetSections] = useState<ShopSection[]>([]);
  const [RotationDate, SetRotationDate] = useState("");

  const Reload = useCallback(() => {
    SetStatus((Current) => (Current === "ok" ? Current : "loading"));

    Invoke<string>("FetchRemotePage", { Url: Project().ItemShopURL })
      .then((Text) => {
        const Payload = JSON.parse(Text) as { Sections?: ShopSection[]; RotationDate?: string };
        const Sections = (Payload.Sections ?? []).filter((Section) => Section.Items?.length > 0);
        SetSections(Sections);
        const Rotation = Payload.RotationDate ? new Date(Payload.RotationDate) : new Date();
        SetRotationDate(Rotation.toLocaleDateString("en-US", { year: "numeric", month: "long", day: "numeric" }));
        SetStatus("ok");
      })
      .catch(() => SetStatus((Current) => (Current === "ok" ? Current : "error")));
  }, []);

  useEffect(() => {
    Reload();
    const Interval = setInterval(Reload, RefreshInterval);
    return () => clearInterval(Interval);
  }, [Reload]);

  return { Status, Sections, RotationDate, Reload };
}
