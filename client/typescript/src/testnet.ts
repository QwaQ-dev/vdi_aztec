import type { ConsumerDeployment } from "./consumer.js";

// Public deployment data only. The final slash is part of the signed descriptor.
export const aztecTestnet = Object.freeze({
  address: "0x10d378d5c55e3277904e799f19d146ead8b5de83e682f776b16f6ef33c53cd36",
  classId: "0x0e80d7402e5916bd157fac9262776292ffe3c86e7307bdda8fce142ab34060a8",
  deploymentTx: "0x1e76b0c0e4e3100650d89d1b64a430cede49d2ce2bc7361ec44c2892901315ee",
  policy: Object.freeze({
    network: "{\"ecosystem\":\"aztec\",\"network\":\"testnet\",\"deployment\":\"vdi-test\"}/",
    operatorSetId: 200,
    operatorSetCommitment: 0x1882800b99fe37b401634230a8ed00810bab3358bbd023c554ef7a331205dfdfn,
    publicKeys: Object.freeze([
      "0x0438ca9cbbcc3f6d191adbca6dd2ddaff6388809b70e130d0e35a67c327d230f0e42322425b3ea2806f21197ecd6b3adcb0125509ac3279b156fdef4c72ae777",
      "0x01cd513097fd257d7202be17e4bef98c83786be12b47bfa016d693798ce9ef52304c8ddd63172b828263b0d5762e4c5f808327230dcc229baeefa5457ce822af",
      "0x0cdffcffdaefa27c3127e20e88411c03928674b4d222bf3c53e060527ca9f6cf2c24e79c615b09a8fd2871e7758c388547fb7264e4c00322b91d6dc402982557",
      "0x0d43d0accf86d0cc4deef6c136fe3681ad2895ac40afae777886477bce3d30bb2d2dc0046e5553701b7633aaa8a6e821a54566e9232ecebbbe3454e162681d3b",
      "0x0ced3f205126359f21962a522667c3f9db2e32c022289630e6bac31eac1b81571a2e2a10fcae3ff5c9fd698a16d706fccd2b5ba8ad257adfe825e8fc29cd63ad",
    ]),
    maxTtl: 2400n,
    maxAge: 1800n,
  } satisfies ConsumerDeployment),
});
