package main

import (
	"flag"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/kazemisoroush/pitstop/internal/ecpolicy"
)

const exitCodeFindings = 1

func main() {
	manifestRoot := flag.String("manifests", "deploy/k8s", "directory of Kubernetes manifests to scan")
	hostCount := flag.Int("hosts", 0, "override the host count the manifests declare")
	rackCount := flag.Int("racks", 0, "number of racks, which manifests cannot declare")
	zoneCount := flag.Int("zones", 0, "number of zones, which manifests cannot declare")
	warningsFail := flag.Bool("warnings-fail", false, "treat warnings as failures")
	flag.Parse()

	if err := run(*manifestRoot, *hostCount, *rackCount, *zoneCount, *warningsFail); err != nil {
		fmt.Fprintf(os.Stderr, "ecguard: %v\n", err)
		os.Exit(exitCodeFindings)
	}
}

func run(manifestRoot string, hostCount int, rackCount int, zoneCount int, warningsFail bool) error {
	pools, topology, err := ecpolicy.NewManifestScanner(manifestRoot).Scan()
	if err != nil {
		return fmt.Errorf("scan %q: %w", manifestRoot, err)
	}

	if hostCount > 0 {
		topology.HostCount = hostCount
	}

	topology.RackCount = rackCount
	topology.ZoneCount = zoneCount

	printTopology(topology, len(pools))
	printPools(pools)

	findings := ecpolicy.NewValidator(topology).Validate(pools)
	if len(findings) == 0 {
		fmt.Println("\nevery declared pool can be placed and can recover from a loss")

		return nil
	}

	fmt.Println()

	errorCount := 0

	for _, finding := range findings {
		fmt.Println(finding)

		if finding.Severity == ecpolicy.SeverityError {
			errorCount++
		}
	}

	if errorCount > 0 {
		return fmt.Errorf("%d pool placements would fail on this cluster: %w", errorCount, errFindings)
	}

	if warningsFail {
		return fmt.Errorf("%d warnings and warnings-fail is set: %w", len(findings), errFindings)
	}

	return nil
}

func printTopology(topology ecpolicy.Topology, poolCount int) {
	fmt.Printf("topology: %d hosts, %d osds, %d racks, %d zones, %d pools declared\n\n",
		topology.HostCount, topology.OSDCount, topology.RackCount, topology.ZoneCount, poolCount)
}

func printPools(pools []ecpolicy.Pool) {
	writer := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)

	_, _ = fmt.Fprintln(writer, "POOL\tSCHEME\tDOMAIN\tNEEDS\tSURVIVES\tRAW PER USABLE")

	for _, pool := range pools {
		_, _ = fmt.Fprintf(writer, "%s\t%s\t%s\t%d\t%d\t%.2fx\n",
			pool.Name, describeScheme(pool), pool.FailureDomain, pool.RequiredDomains(), pool.SurvivableLosses(), pool.RawOverhead())
	}

	_ = writer.Flush()
}

func describeScheme(pool ecpolicy.Pool) string {
	if pool.Erasure() {
		return fmt.Sprintf("ec k=%d m=%d", pool.DataChunks, pool.CodingChunks)
	}

	return fmt.Sprintf("replica x%d", pool.ReplicaSize)
}
