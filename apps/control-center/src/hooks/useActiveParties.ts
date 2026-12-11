import { useMemo } from "react";
import { useQuery } from "@tanstack/react-query";
import { useServerFn } from "@tanstack/react-start";
import { getPublicParties } from "#/lib/server/parties";

/**
 * Hook to retrieve registered political parties from the public directory.
 * Only queried on Election Day views where live comparison across all parties is needed.
 */
export const useActiveParties = (options?: { enabled?: boolean }) => {
	const fetchPublicParties = useServerFn(getPublicParties);

	const { data: publicPartiesData, isLoading, refetch, isFetching } = useQuery({
		queryKey: ["public-parties"],
		queryFn: () => fetchPublicParties(),
		staleTime: Infinity,
		enabled: options?.enabled ?? true,
	});

	const activeParties = publicPartiesData?.data?.parties || [];

	// Map each party's short name (UPPERCASE) to its brand color and logo URL
	const { partyColorMap, partyLogoMap } = useMemo(() => {
		const colorMap = new Map<string, string>();
		const logoMap = new Map<string, string>();

		// Save each party's color and logo by its short name
		for (const p of activeParties) {
			const key = p.short_name?.toUpperCase();

			if (!key) continue;
			if (p.color_hex) colorMap.set(key, p.color_hex);
			if (p.logo) logoMap.set(key, p.logo);
		}

		return { partyColorMap: colorMap, partyLogoMap: logoMap };
	}, [activeParties]);

	return { activeParties, partyColorMap, partyLogoMap, isLoading, isFetching, refetch };
};
