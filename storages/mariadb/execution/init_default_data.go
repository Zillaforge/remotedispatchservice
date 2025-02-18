package execution

import (
	"RemoteDispatchService/constants"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/storages/mariadb/operation"
	"RemoteDispatchService/storages/tables"

	"pegasus-cloud.com/aes/toolkits/tracer"
)

// InitDefaultData ...
func (e *Execution) InitDefaultData() (err error) {
	ctx := tracer.StartEntryContext(tracer.EmptyRequestID)
	// set connection to operation
	e.op = &operation.Operation{}
	e.op.Set(e.conn, e.db)

	// create the default flavor
	createFlavorInput := &common.CreateFlavorInput{
		Flavor: tables.Flavor{
			Name:     "default",
			MetaData: []byte(`{"nodes":"1","cpus_per_task":1,"memory_per_cpu":1024,"partition":"hpc1"}`),
			Provider: "slurm",
		},
	}
	if _, createFlavorErr := e.op.CreateFlavor(ctx, createFlavorInput); createFlavorErr != nil {
		return createFlavorErr
	}

	// create the singularity skeleton
	createSkeletonInput := &common.CreateSkeletonInput{
		Skeleton: tables.Skeleton{
			Name:        "default-singularity",
			Description: "this is default singularity template",
			Source:      "eyJyZXN0ZnVsVGVtcGxhdGUiOnsiam9iIjp7Im5hbWUiOiJ7eyAuSk9CX0lEIH19Iiwibm9kZXMiOiJ7eyAuTk9ERVMgfX0iLCJjcHVzX3Blcl90YXNrIjp7eyAuQ1BVU19QRVJfVEFTSyB9fSwibWVtb3J5X3Blcl9jcHUiOnsibnVtYmVyIjp7eyAuTUVNT1JZX1BFUl9DUFUgfX0sInNldCI6dHJ1ZX0sInRyZXNfcGVyX25vZGUiOiAie3sgLlRSRVNfUEVSX05PREUgfX0iLCJ0YXNrcyI6e3sgZGVmYXVsdE51bGwgLlRBU0tTICJudWxsIiB9fSwidGFza3NfcGVyX25vZGUiOnt7IGRlZmF1bHROdWxsIC5UQVNLU19QRVJfTk9ERSAibnVsbCIgfX0sInRpbWVfbGltaXQiOnt7IGRlZmF1bHROdWxsIC5USU1FX0xJTUlUICJudWxsIiB9fSwiYWNjb3VudCI6Int7IC5BR0VOVF9VU0VSX0dST1VQfX0iLCJjdXJyZW50X3dvcmtpbmdfZGlyZWN0b3J5Ijoie3sgLkNVUlJFTlRfV09SS0lOR19ESVJFQ1RPUlkgfX0iLCJwYXJ0aXRpb24iOiJ7eyAuUEFSVElUSU9OIH19Iiwic3RhbmRhcmRfb3V0cHV0Ijoie3sgLlNUQU5EQVJEX09VVFBVVCB9fSIsImVudmlyb25tZW50Ijp7eyAuRU5WSVJPTk1FTlR9fX0sInNjcmlwdCI6IiMhL2Jpbi9iYXNoXG57ey0gaWYgLlNMVVJNX09VVFBVVF9GT0xERVIgfX1ta2RpciAtcCB7eyAuU0xVUk1fT1VUUFVUX0ZPTERFUiB9fXt7LSBlbmQgfX1cbnt7LSBpZiAuUFJFX1NDUklQVCB9fXt7IC5QUkVfU0NSSVBUIH19e3stIGVuZCB9fVxuc3J1biBzaW5ndWxhcml0eSBydW4ge3stIGlmIC5JTlBVVF9NT1VOVF9QQVRIUyB9fSAtLWJpbmQge3sgLklOUFVUX01PVU5UX1BBVEhTIH19e3stIGVuZCB9fSB7ey0gaWYgLk9VVFBVVF9NT1VOVF9QQVRIUyB9fSAtLWJpbmQge3sgLk9VVFBVVF9NT1VOVF9QQVRIUyB9fXt7LSBlbmQgfX0gLS1uby1ob21lIC0tbm8tbW91bnQgdG1wIHt7LlNJRl9GSUxFfX0gc2ggLWMgJyVzJyAifX0=",
			Type:        constants.SkeletonTypeSingularity,
		},
	}
	if _, createSkeletonErr := e.op.CreateSkeleton(ctx, createSkeletonInput); createSkeletonErr != nil {
		return createSkeletonErr
	}

	// create the nextflow skeleton
	createNFSkeletonInput := &common.CreateSkeletonInput{
		Skeleton: tables.Skeleton{
			Name:        "default-nextflow",
			Description: "this is default nextflow template",
			Source:      "eyJyZXN0ZnVsVGVtcGxhdGUiOnsiam9iIjp7Im5hbWUiOiJ7eyAuSk9CX0lEIH19Iiwibm9kZXMiOiJ7eyAuTk9ERVNfRklYIH19IiwiY3B1c19wZXJfdGFzayI6e3sgLkNQVVNfUEVSX1RBU0tfRklYIH19LCJtZW1vcnlfcGVyX25vZGUiOnsibnVtYmVyIjp7eyAuTUVNT1JZX1BFUl9OT0RFX0ZJWCB9fSwic2V0Ijp0cnVlfSwidHJlc19wZXJfbm9kZSI6ICJ7eyAuVFJFU19QRVJfTk9ERSB9fSIsImFjY291bnQiOiJ7eyAuQUdFTlRfVVNFUl9HUk9VUCB9fSIsImN1cnJlbnRfd29ya2luZ19kaXJlY3RvcnkiOiJ7eyAuQ1VSUkVOVF9XT1JLSU5HX0RJUkVDVE9SWSB9fSIsInBhcnRpdGlvbiI6Int7IC5QQVJUSVRJT05fRklYIH19Iiwic3RhbmRhcmRfb3V0cHV0Ijoie3sgLlNUQU5EQVJEX09VVFBVVCB9fSIsImVudmlyb25tZW50Ijp7eyAuRU5WSVJPTk1FTlQgfX19LCJzY3JpcHQiOiIjIS9iaW4vYmFzaFxue3stIGlmIC5TTFVSTV9PVVRQVVRfRk9MREVSIH19bWtkaXIgLXAge3sgLlNMVVJNX09VVFBVVF9GT0xERVIgfX17ey0gZW5kIH19XG5tb2R1bGUgbG9hZCBzaW5ndWxhcml0eVxubmV4dGZsb3cgLUMge3sgLk5FWFRGTE9XX0NPTkZJRyB9fSBydW4ge3sgLk5FWFRGTE9XX1NDUklQVFMgfX0gIn0sImN1c3RvbUNvbmZpZyI6InByb2Nlc3MuZXhlY3V0b3IgPSAne3sgLkVYRUNVVE9SIH19J1xucHJvY2Vzcy5xdWV1ZSA9ICd7eyAuUEFSVElUSU9OIH19J1xucHJvY2Vzcy5jb250YWluZXIgPSAne3sgLkNPTlRBSU5FUiB9fSdcbnByb2Nlc3MuY2x1c3Rlck9wdGlvbnMgPSAne3suTkVYVEZsT1dfT1VUUFVUfX0gLS1ub2Rlcz17ey5OT0RFU319IC0tY3B1cy1wZXItdGFzaz17ey5DUFVTX1BFUl9UQVNLfX0gLS1tZW0tcGVyLWNwdT17ey5NRU1PUllfUEVSX0NQVX19IC0tYWNjb3VudD17eyAuQUdFTlRfVVNFUl9HUk9VUCB9fSB7e2lmIC5USU1FX0xJTUlUfX0tLXRpbWU9e3sgLlRJTUVfTElNSVQgfX17e2VuZH19IHt7aWYgLlRBU0tTX1BFUl9OT0RFfX0tLXRhc2tzLXBlci1ub2RlPXt7IC5UQVNLU19QRVJfTk9ERSB9fXt7ZW5kfX0ge3tpZiAuVEFTS1N9fS0tdGFza3M9e3sgLlRBU0tTIH19e3tlbmR9fSAtLWdwdXMtcGVyLW5vZGU9e3sgLkdQVVNfUEVSX05PREUgfX0nXG5zaW5ndWxhcml0eS5lbmFibGVkID0gdHJ1ZVxuc2luZ3VsYXJpdHkuYXV0b01vdW50cyA9IGZhbHNlXG5zaW5ndWxhcml0eS5ydW5PcHRpb25zID0gJ3t7LlJVTl9PUFRJT05TfX0nXG50cmFjZS5lbmFibGVkID0gdHJ1ZVxudHJhY2Uub3ZlcndyaXRlID0gdHJ1ZVxudHJhY2UuZmlsZSA9ICd7eyAuRklMRSB9fSdcbnByb2Nlc3MuYmVmb3JlU2NyaXB0PSd7eyAuQkVGT1JFX1NDUklQVCB9fScifQ==",
			Type:        constants.SkeletonTypeNextflow,
		},
	}
	if _, createSkeletonErr := e.op.CreateSkeleton(ctx, createNFSkeletonInput); createSkeletonErr != nil {
		return createSkeletonErr
	}
	return
}
