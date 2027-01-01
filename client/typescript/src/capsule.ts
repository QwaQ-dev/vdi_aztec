import type { prepareConsumption } from "./consumer.js";

type Prepared = Pick<Awaited<ReturnType<typeof prepareConsumption>>, "args">;

/** Noir serialization order. The feed ID selects the slot, not the payload. */
export function vdiCapsuleFields({ args }: Prepared) {
  const [header, keys, indices, limbs, value, valueLen, manifest, manifestLen, feed] = args;
  if (feed.length !== 32 || feed[0] !== 0) throw new Error("Invalid VDI feed slot");
  const slot = feed.reduce((n, b) => (n << 8n) | BigInt(b), 0n);
  const fields = [...header, ...keys.flat(), ...indices, ...limbs.flat(), ...value, valueLen,
    ...manifest, manifestLen].map(x => BigInt(x));
  if (fields.length !== 884) throw new Error("Invalid VDI capsule length");
  return { slot, fields };
}

/** Use the application's own Aztec.js constructors; no second copy of Aztec.js. */
export function buildVdiCapsule<A, F, C>(
  contract: A, scope: A, prepared: Prepared,
  aztec: { Fr: new (value: bigint) => F; Capsule: new (contract: A, slot: F, data: F[], scope: A) => C },
): C {
  const { slot, fields } = vdiCapsuleFields(prepared);
  return new aztec.Capsule(contract, new aztec.Fr(slot), fields.map(x => new aztec.Fr(x)), scope);
}

import { forFeed, type ConsumerDeployment, type VdiClient } from "./consumer.js";

/** Bind trusted policy once. Scope must be the immediate caller of VdiConsumer. */
export function createCapsuleClient<A, F, C>(
  client: VdiClient, policy: ConsumerDeployment,
  aztec: Parameters<typeof buildVdiCapsule<A, F, C>>[3],
) {
  return {
    async getCapsule(feed: Parameters<typeof forFeed>[1], { consumer, scope, ...options }: {
      consumer: A; scope: A; round?: bigint; signal?: AbortSignal;
    }): Promise<C> {
      const prepared = await client.prepare(forFeed(policy, feed), options);
      return buildVdiCapsule(consumer, scope, prepared, aztec);
    },
  };
}
