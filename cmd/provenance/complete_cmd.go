package main

import "github.com/spf13/cobra"

func newCompleteCmd() *cobra.Command {
	cmd := &cobra.Command{}
	// sedum:anchor:command
	// sedum:setArgs:any {"v":2,"tier":"owned","record":"prov-2026-41fb548c","gen":"sha256:ab16226922932a808a4b9a6c810c31a5b43fc33160798014fd551eb900ec3e85","pkg":"sha256:ca644378490be5811d57a9072cb3caf3c807f5d2c6deee0170e1bc58e0c2d3f9","id":{"bin":"provenance","command":"complete"},"kwargs":"sha256:dc2e074345e85f602e064af0310428417b2e864baad860fc19590bd472187fa8","body":"sha256:b30b0c92d5bd257e52e3c8256ebc76c0673d14e4c2e996925a6699b264276231"}
	cmd.Args = cobra.ArbitraryArgs
	// /sedum:setArgs:any
	// sedum:describeCommand {"v":2,"tier":"owned","record":"prov-2026-41fb548c","gen":"sha256:ab16226922932a808a4b9a6c810c31a5b43fc33160798014fd551eb900ec3e85","pkg":"sha256:cb672494161bfe1ff7809e5af7923edd680b02925293c87ba9726637c12e86af","id":{"bin":"provenance","command":"complete"},"kwargs":"sha256:24c5c9b6dc4d913ce55aaae3b94abaf43c7a5264112d141c1d9ddbad9b936937","body":"sha256:37b6fbaf6fb79f64d13a64a60a418a980bee5858085f8aa677806e8c084d90c2"}
	cmd.Use = "complete [id ...]"
	cmd.Short = "Mark open records as implemented (seals each at HEAD; several ids or --with-children share one spec run and one commit)"
	// /sedum:describeCommand
	// sedum:setRun {"v":2,"tier":"owned","record":"prov-2026-41fb548c","gen":"sha256:ab16226922932a808a4b9a6c810c31a5b43fc33160798014fd551eb900ec3e85","pkg":"sha256:5e369d6d2a4af49acd0fc42910733893fbbd57e90acd09046714692a30b3819e","id":{"bin":"provenance","command":"complete"},"kwargs":"sha256:8448526f028d904a182d3f00323d53140a08444c90b13d1b14b2b97926d4053d","body":"sha256:0201b5cbfbe3dde38b2ca3457eb0c2ac4fc75f4c32feb7907e774de1d82e814f"}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		return runComplete(cmd.OutOrStdout(), cmd, args)
	}
	// /sedum:setRun
	// sedum:anchor:flags
	// sedum:addFlag:string {"v":2,"tier":"owned","record":"prov-2026-41fb548c","gen":"sha256:ab16226922932a808a4b9a6c810c31a5b43fc33160798014fd551eb900ec3e85","pkg":"sha256:d873fc5f71035cf617eb56ca6ca05ce36f39842f4f774d2fb6b6816cf95ccc9b","id":{"bin":"provenance","command":"complete","flag":"record"},"kwargs":"sha256:535b9e5a251fc5e2bae6fcebd34019114a5780111a522c2339fdd8264dd4e352","body":"sha256:1344e12a85a11071e8e0b0fa80b37e668ff351fed4320ee76e3b1dea939d6884"}
	cmd.Flags().String("record", "", "Record to mark as implemented (positional ids work too)")
	// /sedum:addFlag:string
	// sedum:addFlag:bool {"v":2,"tier":"owned","record":"prov-2026-41fb548c","gen":"sha256:ab16226922932a808a4b9a6c810c31a5b43fc33160798014fd551eb900ec3e85","pkg":"sha256:d873fc5f71035cf617eb56ca6ca05ce36f39842f4f774d2fb6b6816cf95ccc9b","id":{"bin":"provenance","command":"complete","flag":"force"},"kwargs":"sha256:690a0bd687b20372b24b355c09698c9deb013157d692bce90a664c637a255a9f","body":"sha256:9fafcb48002f0d6f0f59cf3c37dd5f1bf97d5681165af2b640c588a97cf13afe"}
	cmd.Flags().Bool("force", false, "Skip the spec existence check and spec runs")
	// /sedum:addFlag:bool
	// sedum:addFlag:string {"v":2,"tier":"owned","record":"prov-2026-41fb548c","gen":"sha256:ab16226922932a808a4b9a6c810c31a5b43fc33160798014fd551eb900ec3e85","pkg":"sha256:d873fc5f71035cf617eb56ca6ca05ce36f39842f4f774d2fb6b6816cf95ccc9b","id":{"bin":"provenance","command":"complete","flag":"with-children"},"kwargs":"sha256:00f98f01640545ad43deeca501cc3502865ffd3e0017cd84935c1275f7f8cf71","body":"sha256:d3633251d6865d64bc3bdaf5b14ee6b9c81ea306311d46d954598bb5271ddd94"}
	cmd.Flags().String("with-children", "", "Complete every record that implements this blueprint, then the blueprint itself")
	// /sedum:addFlag:string
	// sedum:anchor:subcommands
	return cmd
}
