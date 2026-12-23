// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	projectsettings "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/accessapproval/projectsettings"
	accesslevel "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/accesscontextmanager/accesslevel"
	accesslevelcondition "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/accesscontextmanager/accesslevelcondition"
	accesspolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/accesscontextmanager/accesspolicy"
	accesspolicyiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/accesscontextmanager/accesspolicyiammember"
	serviceperimeter "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/accesscontextmanager/serviceperimeter"
	serviceperimeterresource "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/accesscontextmanager/serviceperimeterresource"
	domain "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/activedirectory/domain"
	backup "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/alloydb/backup"
	cluster "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/alloydb/cluster"
	instance "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/alloydb/instance"
	user "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/alloydb/user"
	addonsconfig "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/apigee/addonsconfig"
	endpointattachment "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/apigee/endpointattachment"
	envgroup "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/apigee/envgroup"
	envgroupattachment "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/apigee/envgroupattachment"
	environment "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/apigee/environment"
	environmentiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/apigee/environmentiammember"
	envkeystore "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/apigee/envkeystore"
	envreferences "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/apigee/envreferences"
	instanceapigee "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/apigee/instance"
	instanceattachment "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/apigee/instanceattachment"
	keystoresaliaseskeycertfile "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/apigee/keystoresaliaseskeycertfile"
	nataddress "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/apigee/nataddress"
	organization "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/apigee/organization"
	syncauthorization "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/apigee/syncauthorization"
	targetserver "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/apigee/targetserver"
	application "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/appengine/application"
	applicationurldispatchrules "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/appengine/applicationurldispatchrules"
	firewallrule "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/appengine/firewallrule"
	servicenetworksettings "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/appengine/servicenetworksettings"
	standardappversion "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/appengine/standardappversion"
	registryrepository "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/artifact/registryrepository"
	registryrepositoryiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/artifact/registryrepositoryiammember"
	backupplan "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/backupdr/backupplan"
	backupplanassociation "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/backupdr/backupplanassociation"
	backupvault "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/backupdr/backupvault"
	appconnection "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/beyondcorp/appconnection"
	appconnector "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/beyondcorp/appconnector"
	appgateway "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/beyondcorp/appgateway"
	analyticshubdataexchange "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigquery/analyticshubdataexchange"
	analyticshubdataexchangeiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigquery/analyticshubdataexchangeiammember"
	analyticshublisting "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigquery/analyticshublisting"
	analyticshublistingsubscription "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigquery/analyticshublistingsubscription"
	connection "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigquery/connection"
	dataset "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigquery/dataset"
	datasetaccess "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigquery/datasetaccess"
	datasetiambinding "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigquery/datasetiambinding"
	datasetiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigquery/datasetiammember"
	datasetiampolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigquery/datasetiampolicy"
	datatransferconfig "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigquery/datatransferconfig"
	job "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigquery/job"
	reservation "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigquery/reservation"
	reservationassignment "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigquery/reservationassignment"
	routine "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigquery/routine"
	table "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigquery/table"
	tableiambinding "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigquery/tableiambinding"
	tableiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigquery/tableiammember"
	tableiampolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigquery/tableiampolicy"
	appprofile "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigtable/appprofile"
	garbagecollectionpolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigtable/garbagecollectionpolicy"
	instancebigtable "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigtable/instance"
	instanceiambinding "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigtable/instanceiambinding"
	instanceiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigtable/instanceiammember"
	instanceiampolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigtable/instanceiampolicy"
	tablebigtable "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigtable/table"
	tableiambindingbigtable "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigtable/tableiambinding"
	tableiammemberbigtable "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigtable/tableiammember"
	tableiampolicybigtable "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/bigtable/tableiampolicy"
	attestor "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/binaryauthorization/attestor"
	policy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/binaryauthorization/policy"
	certificate "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/certificatemanager/certificate"
	certificatemap "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/certificatemanager/certificatemap"
	certificatemapentry "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/certificatemanager/certificatemapentry"
	dnsauthorization "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/certificatemanager/dnsauthorization"
	trustconfig "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/certificatemanager/trustconfig"
	idsendpoint "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloud/idsendpoint"
	trigger "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudbuild/trigger"
	workerpool "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudbuild/workerpool"
	function "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudfunctions/function"
	functioniammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudfunctions/functioniammember"
	functioncloudfunctions2 "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudfunctions2/function"
	group "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudidentity/group"
	groupmembership "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudidentity/groupmembership"
	folder "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudplatform/folder"
	folderiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudplatform/folderiammember"
	organizationiamauditconfig "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudplatform/organizationiamauditconfig"
	organizationiamcustomrole "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudplatform/organizationiamcustomrole"
	organizationiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudplatform/organizationiammember"
	project "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudplatform/project"
	projectdefaultserviceaccounts "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudplatform/projectdefaultserviceaccounts"
	projectiamauditconfig "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudplatform/projectiamauditconfig"
	projectiamcustomrole "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudplatform/projectiamcustomrole"
	projectiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudplatform/projectiammember"
	projectservice "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudplatform/projectservice"
	projectusageexportbucket "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudplatform/projectusageexportbucket"
	serviceaccount "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudplatform/serviceaccount"
	serviceaccountiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudplatform/serviceaccountiammember"
	serviceaccountkey "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudplatform/serviceaccountkey"
	servicenetworkingpeereddnsdomain "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudplatform/servicenetworkingpeereddnsdomain"
	quotapreference "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudquotas/quotapreference"
	domainmapping "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudrun/domainmapping"
	service "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudrun/service"
	serviceiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudrun/serviceiammember"
	v2job "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudrun/v2job"
	v2jobiambinding "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudrun/v2jobiambinding"
	v2jobiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudrun/v2jobiammember"
	v2jobiampolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudrun/v2jobiampolicy"
	v2service "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudrun/v2service"
	jobcloudscheduler "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudscheduler/job"
	queue "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudtasks/queue"
	queueiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/cloudtasks/queueiammember"
	environmentcomposer "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/composer/environment"
	address "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/address"
	attacheddisk "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/attacheddisk"
	autoscaler "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/autoscaler"
	backendbucket "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/backendbucket"
	backendbucketsignedurlkey "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/backendbucketsignedurlkey"
	backendservice "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/backendservice"
	backendservicesignedurlkey "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/backendservicesignedurlkey"
	disk "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/disk"
	diskiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/diskiammember"
	diskresourcepolicyattachment "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/diskresourcepolicyattachment"
	externalvpngateway "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/externalvpngateway"
	firewall "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/firewall"
	firewallpolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/firewallpolicy"
	firewallpolicyassociation "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/firewallpolicyassociation"
	firewallpolicyrule "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/firewallpolicyrule"
	forwardingrule "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/forwardingrule"
	globaladdress "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/globaladdress"
	globalforwardingrule "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/globalforwardingrule"
	globalnetworkendpoint "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/globalnetworkendpoint"
	globalnetworkendpointgroup "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/globalnetworkendpointgroup"
	havpngateway "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/havpngateway"
	healthcheck "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/healthcheck"
	httphealthcheck "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/httphealthcheck"
	httpshealthcheck "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/httpshealthcheck"
	image "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/image"
	imageiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/imageiammember"
	instancecompute "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/instance"
	instancefromtemplate "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/instancefromtemplate"
	instancegroup "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/instancegroup"
	instancegroupmanager "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/instancegroupmanager"
	instancegroupnamedport "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/instancegroupnamedport"
	instanceiammembercompute "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/instanceiammember"
	instancetemplate "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/instancetemplate"
	interconnectattachment "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/interconnectattachment"
	managedsslcertificate "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/managedsslcertificate"
	network "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/network"
	networkendpoint "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/networkendpoint"
	networkendpointgroup "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/networkendpointgroup"
	networkfirewallpolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/networkfirewallpolicy"
	networkfirewallpolicyassociation "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/networkfirewallpolicyassociation"
	networkfirewallpolicyrule "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/networkfirewallpolicyrule"
	networkpeering "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/networkpeering"
	networkpeeringroutesconfig "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/networkpeeringroutesconfig"
	nodegroup "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/nodegroup"
	nodetemplate "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/nodetemplate"
	packetmirroring "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/packetmirroring"
	perinstanceconfig "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/perinstanceconfig"
	projectcloudarmortier "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/projectcloudarmortier"
	projectdefaultnetworktier "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/projectdefaultnetworktier"
	projectmetadata "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/projectmetadata"
	projectmetadataitem "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/projectmetadataitem"
	regionautoscaler "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/regionautoscaler"
	regionbackendservice "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/regionbackendservice"
	regiondisk "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/regiondisk"
	regiondiskiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/regiondiskiammember"
	regiondiskresourcepolicyattachment "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/regiondiskresourcepolicyattachment"
	regionhealthcheck "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/regionhealthcheck"
	regioninstancegroupmanager "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/regioninstancegroupmanager"
	regionnetworkendpoint "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/regionnetworkendpoint"
	regionnetworkendpointgroup "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/regionnetworkendpointgroup"
	regionnetworkfirewallpolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/regionnetworkfirewallpolicy"
	regionnetworkfirewallpolicyassociation "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/regionnetworkfirewallpolicyassociation"
	regionperinstanceconfig "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/regionperinstanceconfig"
	regionsecuritypolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/regionsecuritypolicy"
	regionsslcertificate "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/regionsslcertificate"
	regionsslpolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/regionsslpolicy"
	regiontargethttpproxy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/regiontargethttpproxy"
	regiontargethttpsproxy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/regiontargethttpsproxy"
	regiontargettcpproxy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/regiontargettcpproxy"
	regionurlmap "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/regionurlmap"
	reservationcompute "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/reservation"
	resourcepolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/resourcepolicy"
	route "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/route"
	router "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/router"
	routerinterface "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/routerinterface"
	routernat "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/routernat"
	routerpeer "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/routerpeer"
	securitypolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/securitypolicy"
	serviceattachment "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/serviceattachment"
	sharedvpchostproject "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/sharedvpchostproject"
	sharedvpcserviceproject "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/sharedvpcserviceproject"
	snapshot "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/snapshot"
	snapshotiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/snapshotiammember"
	sslcertificate "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/sslcertificate"
	sslpolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/sslpolicy"
	subnetwork "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/subnetwork"
	subnetworkiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/subnetworkiammember"
	targetgrpcproxy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/targetgrpcproxy"
	targethttpproxy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/targethttpproxy"
	targethttpsproxy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/targethttpsproxy"
	targetinstance "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/targetinstance"
	targetpool "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/targetpool"
	targetsslproxy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/targetsslproxy"
	targettcpproxy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/targettcpproxy"
	urlmap "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/urlmap"
	vpngateway "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/vpngateway"
	vpntunnel "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/compute/vpntunnel"
	clustercontainer "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/container/cluster"
	nodepool "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/container/nodepool"
	registry "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/container/registry"
	note "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/containeranalysis/note"
	clustercontainerattached "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/containerattached/cluster"
	clustercontaineraws "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/containeraws/cluster"
	nodepoolcontaineraws "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/containeraws/nodepool"
	client "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/containerazure/client"
	clustercontainerazure "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/containerazure/cluster"
	nodepoolcontainerazure "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/containerazure/nodepool"
	entry "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/datacatalog/entry"
	entrygroup "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/datacatalog/entrygroup"
	policytag "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/datacatalog/policytag"
	tag "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/datacatalog/tag"
	tagtemplate "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/datacatalog/tagtemplate"
	taxonomy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/datacatalog/taxonomy"
	jobdataflow "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dataflow/job"
	instancedatafusion "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/datafusion/instance"
	deidentifytemplate "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/datalossprevention/deidentifytemplate"
	inspecttemplate "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/datalossprevention/inspecttemplate"
	jobtrigger "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/datalossprevention/jobtrigger"
	storedinfotype "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/datalossprevention/storedinfotype"
	aspecttype "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dataplex/aspecttype"
	asset "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dataplex/asset"
	lake "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dataplex/lake"
	lakeiampolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dataplex/lakeiampolicy"
	zone "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dataplex/zone"
	autoscalingpolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dataproc/autoscalingpolicy"
	clusterdataproc "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dataproc/cluster"
	jobdataproc "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dataproc/job"
	metastoreservice "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dataproc/metastoreservice"
	workflowtemplate "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dataproc/workflowtemplate"
	connectionprofile "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/datastream/connectionprofile"
	privateconnection "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/datastream/privateconnection"
	stream "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/datastream/stream"
	connectaccountconnector "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/developerconnect/connectaccountconnector"
	connectconnection "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/developerconnect/connectconnection"
	connectgitrepositorylink "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/developerconnect/connectgitrepositorylink"
	agent "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dialogflowcx/agent"
	entitytype "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dialogflowcx/entitytype"
	environmentdialogflowcx "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dialogflowcx/environment"
	flow "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dialogflowcx/flow"
	intent "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dialogflowcx/intent"
	page "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dialogflowcx/page"
	version "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dialogflowcx/version"
	webhook "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dialogflowcx/webhook"
	managedzone "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dns/managedzone"
	managedzoneiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dns/managedzoneiammember"
	policydns "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dns/policy"
	recordset "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dns/recordset"
	responsepolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dns/responsepolicy"
	responsepolicyrule "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/dns/responsepolicyrule"
	processor "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/documentai/processor"
	contact "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/essentialcontacts/contact"
	channel "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/eventarc/channel"
	googlechannelconfig "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/eventarc/googlechannelconfig"
	triggereventarc "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/eventarc/trigger"
	backupfilestore "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/filestore/backup"
	instancefilestore "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/filestore/instance"
	snapshotfilestore "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/filestore/snapshot"
	release "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/firebaserules/release"
	ruleset "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/firebaserules/ruleset"
	backupschedule "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/firestore/backupschedule"
	database "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/firestore/database"
	field "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/firestore/field"
	index "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/firestore/index"
	coderepositoryindex "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/gemini/coderepositoryindex"
	codetoolssetting "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/gemini/codetoolssetting"
	datasharingwithgooglesetting "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/gemini/datasharingwithgooglesetting"
	geminigcpenablementsetting "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/gemini/geminigcpenablementsetting"
	loggingsetting "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/gemini/loggingsetting"
	releasechannelsetting "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/gemini/releasechannelsetting"
	repositorygroup "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/gemini/repositorygroup"
	backupbackupplan "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/gke/backupbackupplan"
	membership "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/gkehub/membership"
	membershipiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/gkehub/membershipiammember"
	consentstore "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/healthcare/consentstore"
	datasethealthcare "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/healthcare/dataset"
	datasetiammemberhealthcare "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/healthcare/datasetiammember"
	denypolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/denypolicy"
	folderpolicybinding "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/folderpolicybinding"
	oauthclient "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/oauthclient"
	oauthclientcredential "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/oauthclientcredential"
	organizationpolicybinding "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/organizationpolicybinding"
	principalaccessboundarypolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/principalaccessboundarypolicy"
	projectpolicybinding "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/projectpolicybinding"
	workloadidentitypool "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/workloadidentitypool"
	workloadidentitypoolprovider "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/workloadidentitypoolprovider"
	appengineserviceiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iap/appengineserviceiammember"
	appengineversioniammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iap/appengineversioniammember"
	tunneliammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iap/tunneliammember"
	webbackendserviceiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iap/webbackendserviceiammember"
	webiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iap/webiammember"
	webtypeappengineiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iap/webtypeappengineiammember"
	webtypecomputeiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iap/webtypecomputeiammember"
	config "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/identityplatform/config"
	defaultsupportedidpconfig "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/identityplatform/defaultsupportedidpconfig"
	inboundsamlconfig "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/identityplatform/inboundsamlconfig"
	oauthidpconfig "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/identityplatform/oauthidpconfig"
	tenant "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/identityplatform/tenant"
	tenantdefaultsupportedidpconfig "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/identityplatform/tenantdefaultsupportedidpconfig"
	tenantinboundsamlconfig "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/identityplatform/tenantinboundsamlconfig"
	tenantoauthidpconfig "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/identityplatform/tenantoauthidpconfig"
	cryptokey "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/kms/cryptokey"
	cryptokeyiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/kms/cryptokeyiammember"
	cryptokeyversion "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/kms/cryptokeyversion"
	keyring "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/kms/keyring"
	keyringiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/kms/keyringiammember"
	keyringimportjob "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/kms/keyringimportjob"
	secretciphertext "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/kms/secretciphertext"
	folderbucketconfig "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/logging/folderbucketconfig"
	folderexclusion "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/logging/folderexclusion"
	foldersink "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/logging/foldersink"
	logview "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/logging/logview"
	metric "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/logging/metric"
	projectbucketconfig "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/logging/projectbucketconfig"
	projectexclusion "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/logging/projectexclusion"
	projectsink "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/logging/projectsink"
	acl "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/managedkafka/acl"
	clustermanagedkafka "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/managedkafka/cluster"
	connectcluster "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/managedkafka/connectcluster"
	connector "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/managedkafka/connector"
	topic "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/managedkafka/topic"
	instancememcache "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/memcache/instance"
	instancememorystore "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/memorystore/instance"
	instancedesiredusercreatedendpoints "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/memorystore/instancedesiredusercreatedendpoints"
	model "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/mlengine/model"
	floorsetting "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/modelarmor/floorsetting"
	template "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/modelarmor/template"
	alertpolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/monitoring/alertpolicy"
	customservice "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/monitoring/customservice"
	dashboard "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/monitoring/dashboard"
	groupmonitoring "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/monitoring/group"
	metricdescriptor "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/monitoring/metricdescriptor"
	monitoredproject "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/monitoring/monitoredproject"
	notificationchannel "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/monitoring/notificationchannel"
	servicemonitoring "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/monitoring/service"
	slo "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/monitoring/slo"
	uptimecheckconfig "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/monitoring/uptimecheckconfig"
	groupnetworkconnectivity "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/networkconnectivity/group"
	hub "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/networkconnectivity/hub"
	internalrange "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/networkconnectivity/internalrange"
	regionalendpoint "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/networkconnectivity/regionalendpoint"
	serviceconnectionpolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/networkconnectivity/serviceconnectionpolicy"
	spoke "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/networkconnectivity/spoke"
	connectivitytest "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/networkmanagement/connectivitytest"
	addressgroup "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/networksecurity/addressgroup"
	backendauthenticationconfig "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/networksecurity/backendauthenticationconfig"
	clienttlspolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/networksecurity/clienttlspolicy"
	dnsthreatdetector "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/networksecurity/dnsthreatdetector"
	gatewaysecuritypolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/networksecurity/gatewaysecuritypolicy"
	gatewaysecuritypolicyrule "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/networksecurity/gatewaysecuritypolicyrule"
	servertlspolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/networksecurity/servertlspolicy"
	tlsinspectionpolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/networksecurity/tlsinspectionpolicy"
	urllists "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/networksecurity/urllists"
	gateway "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/networkservices/gateway"
	lbtrafficextension "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/networkservices/lbtrafficextension"
	wasmplugin "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/networkservices/wasmplugin"
	environmentnotebooks "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/notebooks/environment"
	instancenotebooks "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/notebooks/instance"
	instanceiammembernotebooks "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/notebooks/instanceiammember"
	runtime "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/notebooks/runtime"
	runtimeiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/notebooks/runtimeiammember"
	customconstraint "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/orgpolicy/customconstraint"
	policyorgpolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/orgpolicy/policy"
	ospolicyassignment "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/osconfig/ospolicyassignment"
	patchdeployment "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/osconfig/patchdeployment"
	sshpublickey "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/oslogin/sshpublickey"
	capool "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/privateca/capool"
	capooliammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/privateca/capooliammember"
	certificateprivateca "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/privateca/certificate"
	certificateauthority "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/privateca/certificateauthority"
	certificatetemplate "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/privateca/certificatetemplate"
	certificatetemplateiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/privateca/certificatetemplateiammember"
	providerconfig "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/providerconfig"
	litereservation "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/pubsub/litereservation"
	litesubscription "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/pubsub/litesubscription"
	litetopic "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/pubsub/litetopic"
	schema "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/pubsub/schema"
	subscription "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/pubsub/subscription"
	subscriptioniammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/pubsub/subscriptioniammember"
	topicpubsub "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/pubsub/topic"
	topiciammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/pubsub/topiciammember"
	clusterredis "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/redis/cluster"
	clusterusercreatedconnections "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/redis/clusterusercreatedconnections"
	instanceredis "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/redis/instance"
	secret "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/secretmanager/secret"
	secretiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/secretmanager/secretiammember"
	secretversion "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/secretmanager/secretversion"
	connectionservicenetworking "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/servicenetworking/connection"
	repository "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/sourcerepo/repository"
	repositoryiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/sourcerepo/repositoryiammember"
	backupschedulespanner "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/spanner/backupschedule"
	databasespanner "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/spanner/database"
	databaseiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/spanner/databaseiammember"
	instancespanner "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/spanner/instance"
	instanceiammemberspanner "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/spanner/instanceiammember"
	databasesql "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/sql/database"
	databaseinstance "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/sql/databaseinstance"
	sourcerepresentationinstance "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/sql/sourcerepresentationinstance"
	sslcert "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/sql/sslcert"
	usersql "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/sql/user"
	bucket "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/storage/bucket"
	bucketaccesscontrol "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/storage/bucketaccesscontrol"
	bucketacl "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/storage/bucketacl"
	bucketiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/storage/bucketiammember"
	bucketiampolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/storage/bucketiampolicy"
	bucketobject "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/storage/bucketobject"
	defaultobjectaccesscontrol "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/storage/defaultobjectaccesscontrol"
	defaultobjectacl "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/storage/defaultobjectacl"
	hmackey "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/storage/hmackey"
	insightsreportconfig "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/storage/insightsreportconfig"
	managedfolder "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/storage/managedfolder"
	managedfolderiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/storage/managedfolderiammember"
	notification "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/storage/notification"
	objectaccesscontrol "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/storage/objectaccesscontrol"
	objectacl "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/storage/objectacl"
	agentpool "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/storagetransfer/agentpool"
	jobstoragetransfer "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/storagetransfer/job"
	locationtagbinding "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/tags/locationtagbinding"
	tagbinding "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/tags/tagbinding"
	tagkey "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/tags/tagkey"
	tagvalue "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/tags/tagvalue"
	collection "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/vectorsearch/collection"
	indexvectorsearch "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/vectorsearch/index"
	datasetvertexai "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/vertexai/dataset"
	featurestore "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/vertexai/featurestore"
	featurestoreentitytype "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/vertexai/featurestoreentitytype"
	reasoningengine "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/vertexai/reasoningengine"
	reasoningengineiambinding "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/vertexai/reasoningengineiambinding"
	reasoningengineiammember "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/vertexai/reasoningengineiammember"
	reasoningengineiampolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/vertexai/reasoningengineiampolicy"
	tensorboard "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/vertexai/tensorboard"
	connectorvpcaccess "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/vpcaccess/connector"
	workflow "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/workflows/workflow"
	serviceagent "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/workloadidentity/serviceagent"
)

// Setup_monolith creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup_monolith(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		projectsettings.Setup,
		accesslevel.Setup,
		accesslevelcondition.Setup,
		accesspolicy.Setup,
		accesspolicyiammember.Setup,
		serviceperimeter.Setup,
		serviceperimeterresource.Setup,
		domain.Setup,
		backup.Setup,
		cluster.Setup,
		instance.Setup,
		user.Setup,
		addonsconfig.Setup,
		endpointattachment.Setup,
		envgroup.Setup,
		envgroupattachment.Setup,
		environment.Setup,
		environmentiammember.Setup,
		envkeystore.Setup,
		envreferences.Setup,
		instanceapigee.Setup,
		instanceattachment.Setup,
		keystoresaliaseskeycertfile.Setup,
		nataddress.Setup,
		organization.Setup,
		syncauthorization.Setup,
		targetserver.Setup,
		application.Setup,
		applicationurldispatchrules.Setup,
		firewallrule.Setup,
		servicenetworksettings.Setup,
		standardappversion.Setup,
		registryrepository.Setup,
		registryrepositoryiammember.Setup,
		backupplan.Setup,
		backupplanassociation.Setup,
		backupvault.Setup,
		appconnection.Setup,
		appconnector.Setup,
		appgateway.Setup,
		analyticshubdataexchange.Setup,
		analyticshubdataexchangeiammember.Setup,
		analyticshublisting.Setup,
		analyticshublistingsubscription.Setup,
		connection.Setup,
		dataset.Setup,
		datasetaccess.Setup,
		datasetiambinding.Setup,
		datasetiammember.Setup,
		datasetiampolicy.Setup,
		datatransferconfig.Setup,
		job.Setup,
		reservation.Setup,
		reservationassignment.Setup,
		routine.Setup,
		table.Setup,
		tableiambinding.Setup,
		tableiammember.Setup,
		tableiampolicy.Setup,
		appprofile.Setup,
		garbagecollectionpolicy.Setup,
		instancebigtable.Setup,
		instanceiambinding.Setup,
		instanceiammember.Setup,
		instanceiampolicy.Setup,
		tablebigtable.Setup,
		tableiambindingbigtable.Setup,
		tableiammemberbigtable.Setup,
		tableiampolicybigtable.Setup,
		attestor.Setup,
		policy.Setup,
		certificate.Setup,
		certificatemap.Setup,
		certificatemapentry.Setup,
		dnsauthorization.Setup,
		trustconfig.Setup,
		idsendpoint.Setup,
		trigger.Setup,
		workerpool.Setup,
		function.Setup,
		functioniammember.Setup,
		functioncloudfunctions2.Setup,
		group.Setup,
		groupmembership.Setup,
		folder.Setup,
		folderiammember.Setup,
		organizationiamauditconfig.Setup,
		organizationiamcustomrole.Setup,
		organizationiammember.Setup,
		project.Setup,
		projectdefaultserviceaccounts.Setup,
		projectiamauditconfig.Setup,
		projectiamcustomrole.Setup,
		projectiammember.Setup,
		projectservice.Setup,
		projectusageexportbucket.Setup,
		serviceaccount.Setup,
		serviceaccountiammember.Setup,
		serviceaccountkey.Setup,
		servicenetworkingpeereddnsdomain.Setup,
		quotapreference.Setup,
		domainmapping.Setup,
		service.Setup,
		serviceiammember.Setup,
		v2job.Setup,
		v2jobiambinding.Setup,
		v2jobiammember.Setup,
		v2jobiampolicy.Setup,
		v2service.Setup,
		jobcloudscheduler.Setup,
		queue.Setup,
		queueiammember.Setup,
		environmentcomposer.Setup,
		address.Setup,
		attacheddisk.Setup,
		autoscaler.Setup,
		backendbucket.Setup,
		backendbucketsignedurlkey.Setup,
		backendservice.Setup,
		backendservicesignedurlkey.Setup,
		disk.Setup,
		diskiammember.Setup,
		diskresourcepolicyattachment.Setup,
		externalvpngateway.Setup,
		firewall.Setup,
		firewallpolicy.Setup,
		firewallpolicyassociation.Setup,
		firewallpolicyrule.Setup,
		forwardingrule.Setup,
		globaladdress.Setup,
		globalforwardingrule.Setup,
		globalnetworkendpoint.Setup,
		globalnetworkendpointgroup.Setup,
		havpngateway.Setup,
		healthcheck.Setup,
		httphealthcheck.Setup,
		httpshealthcheck.Setup,
		image.Setup,
		imageiammember.Setup,
		instancecompute.Setup,
		instancefromtemplate.Setup,
		instancegroup.Setup,
		instancegroupmanager.Setup,
		instancegroupnamedport.Setup,
		instanceiammembercompute.Setup,
		instancetemplate.Setup,
		interconnectattachment.Setup,
		managedsslcertificate.Setup,
		network.Setup,
		networkendpoint.Setup,
		networkendpointgroup.Setup,
		networkfirewallpolicy.Setup,
		networkfirewallpolicyassociation.Setup,
		networkfirewallpolicyrule.Setup,
		networkpeering.Setup,
		networkpeeringroutesconfig.Setup,
		nodegroup.Setup,
		nodetemplate.Setup,
		packetmirroring.Setup,
		perinstanceconfig.Setup,
		projectcloudarmortier.Setup,
		projectdefaultnetworktier.Setup,
		projectmetadata.Setup,
		projectmetadataitem.Setup,
		regionautoscaler.Setup,
		regionbackendservice.Setup,
		regiondisk.Setup,
		regiondiskiammember.Setup,
		regiondiskresourcepolicyattachment.Setup,
		regionhealthcheck.Setup,
		regioninstancegroupmanager.Setup,
		regionnetworkendpoint.Setup,
		regionnetworkendpointgroup.Setup,
		regionnetworkfirewallpolicy.Setup,
		regionnetworkfirewallpolicyassociation.Setup,
		regionperinstanceconfig.Setup,
		regionsecuritypolicy.Setup,
		regionsslcertificate.Setup,
		regionsslpolicy.Setup,
		regiontargethttpproxy.Setup,
		regiontargethttpsproxy.Setup,
		regiontargettcpproxy.Setup,
		regionurlmap.Setup,
		reservationcompute.Setup,
		resourcepolicy.Setup,
		route.Setup,
		router.Setup,
		routerinterface.Setup,
		routernat.Setup,
		routerpeer.Setup,
		securitypolicy.Setup,
		serviceattachment.Setup,
		sharedvpchostproject.Setup,
		sharedvpcserviceproject.Setup,
		snapshot.Setup,
		snapshotiammember.Setup,
		sslcertificate.Setup,
		sslpolicy.Setup,
		subnetwork.Setup,
		subnetworkiammember.Setup,
		targetgrpcproxy.Setup,
		targethttpproxy.Setup,
		targethttpsproxy.Setup,
		targetinstance.Setup,
		targetpool.Setup,
		targetsslproxy.Setup,
		targettcpproxy.Setup,
		urlmap.Setup,
		vpngateway.Setup,
		vpntunnel.Setup,
		clustercontainer.Setup,
		nodepool.Setup,
		registry.Setup,
		note.Setup,
		clustercontainerattached.Setup,
		clustercontaineraws.Setup,
		nodepoolcontaineraws.Setup,
		client.Setup,
		clustercontainerazure.Setup,
		nodepoolcontainerazure.Setup,
		entry.Setup,
		entrygroup.Setup,
		policytag.Setup,
		tag.Setup,
		tagtemplate.Setup,
		taxonomy.Setup,
		jobdataflow.Setup,
		instancedatafusion.Setup,
		deidentifytemplate.Setup,
		inspecttemplate.Setup,
		jobtrigger.Setup,
		storedinfotype.Setup,
		aspecttype.Setup,
		asset.Setup,
		lake.Setup,
		lakeiampolicy.Setup,
		zone.Setup,
		autoscalingpolicy.Setup,
		clusterdataproc.Setup,
		jobdataproc.Setup,
		metastoreservice.Setup,
		workflowtemplate.Setup,
		connectionprofile.Setup,
		privateconnection.Setup,
		stream.Setup,
		connectaccountconnector.Setup,
		connectconnection.Setup,
		connectgitrepositorylink.Setup,
		agent.Setup,
		entitytype.Setup,
		environmentdialogflowcx.Setup,
		flow.Setup,
		intent.Setup,
		page.Setup,
		version.Setup,
		webhook.Setup,
		managedzone.Setup,
		managedzoneiammember.Setup,
		policydns.Setup,
		recordset.Setup,
		responsepolicy.Setup,
		responsepolicyrule.Setup,
		processor.Setup,
		contact.Setup,
		channel.Setup,
		googlechannelconfig.Setup,
		triggereventarc.Setup,
		backupfilestore.Setup,
		instancefilestore.Setup,
		snapshotfilestore.Setup,
		release.Setup,
		ruleset.Setup,
		backupschedule.Setup,
		database.Setup,
		field.Setup,
		index.Setup,
		coderepositoryindex.Setup,
		codetoolssetting.Setup,
		datasharingwithgooglesetting.Setup,
		geminigcpenablementsetting.Setup,
		loggingsetting.Setup,
		releasechannelsetting.Setup,
		repositorygroup.Setup,
		backupbackupplan.Setup,
		membership.Setup,
		membershipiammember.Setup,
		consentstore.Setup,
		datasethealthcare.Setup,
		datasetiammemberhealthcare.Setup,
		denypolicy.Setup,
		folderpolicybinding.Setup,
		oauthclient.Setup,
		oauthclientcredential.Setup,
		organizationpolicybinding.Setup,
		principalaccessboundarypolicy.Setup,
		projectpolicybinding.Setup,
		workloadidentitypool.Setup,
		workloadidentitypoolprovider.Setup,
		appengineserviceiammember.Setup,
		appengineversioniammember.Setup,
		tunneliammember.Setup,
		webbackendserviceiammember.Setup,
		webiammember.Setup,
		webtypeappengineiammember.Setup,
		webtypecomputeiammember.Setup,
		config.Setup,
		defaultsupportedidpconfig.Setup,
		inboundsamlconfig.Setup,
		oauthidpconfig.Setup,
		tenant.Setup,
		tenantdefaultsupportedidpconfig.Setup,
		tenantinboundsamlconfig.Setup,
		tenantoauthidpconfig.Setup,
		cryptokey.Setup,
		cryptokeyiammember.Setup,
		cryptokeyversion.Setup,
		keyring.Setup,
		keyringiammember.Setup,
		keyringimportjob.Setup,
		secretciphertext.Setup,
		folderbucketconfig.Setup,
		folderexclusion.Setup,
		foldersink.Setup,
		logview.Setup,
		metric.Setup,
		projectbucketconfig.Setup,
		projectexclusion.Setup,
		projectsink.Setup,
		acl.Setup,
		clustermanagedkafka.Setup,
		connectcluster.Setup,
		connector.Setup,
		topic.Setup,
		instancememcache.Setup,
		instancememorystore.Setup,
		instancedesiredusercreatedendpoints.Setup,
		model.Setup,
		floorsetting.Setup,
		template.Setup,
		alertpolicy.Setup,
		customservice.Setup,
		dashboard.Setup,
		groupmonitoring.Setup,
		metricdescriptor.Setup,
		monitoredproject.Setup,
		notificationchannel.Setup,
		servicemonitoring.Setup,
		slo.Setup,
		uptimecheckconfig.Setup,
		groupnetworkconnectivity.Setup,
		hub.Setup,
		internalrange.Setup,
		regionalendpoint.Setup,
		serviceconnectionpolicy.Setup,
		spoke.Setup,
		connectivitytest.Setup,
		addressgroup.Setup,
		backendauthenticationconfig.Setup,
		clienttlspolicy.Setup,
		dnsthreatdetector.Setup,
		gatewaysecuritypolicy.Setup,
		gatewaysecuritypolicyrule.Setup,
		servertlspolicy.Setup,
		tlsinspectionpolicy.Setup,
		urllists.Setup,
		gateway.Setup,
		lbtrafficextension.Setup,
		wasmplugin.Setup,
		environmentnotebooks.Setup,
		instancenotebooks.Setup,
		instanceiammembernotebooks.Setup,
		runtime.Setup,
		runtimeiammember.Setup,
		customconstraint.Setup,
		policyorgpolicy.Setup,
		ospolicyassignment.Setup,
		patchdeployment.Setup,
		sshpublickey.Setup,
		capool.Setup,
		capooliammember.Setup,
		certificateprivateca.Setup,
		certificateauthority.Setup,
		certificatetemplate.Setup,
		certificatetemplateiammember.Setup,
		providerconfig.Setup,
		litereservation.Setup,
		litesubscription.Setup,
		litetopic.Setup,
		schema.Setup,
		subscription.Setup,
		subscriptioniammember.Setup,
		topicpubsub.Setup,
		topiciammember.Setup,
		clusterredis.Setup,
		clusterusercreatedconnections.Setup,
		instanceredis.Setup,
		secret.Setup,
		secretiammember.Setup,
		secretversion.Setup,
		connectionservicenetworking.Setup,
		repository.Setup,
		repositoryiammember.Setup,
		backupschedulespanner.Setup,
		databasespanner.Setup,
		databaseiammember.Setup,
		instancespanner.Setup,
		instanceiammemberspanner.Setup,
		databasesql.Setup,
		databaseinstance.Setup,
		sourcerepresentationinstance.Setup,
		sslcert.Setup,
		usersql.Setup,
		bucket.Setup,
		bucketaccesscontrol.Setup,
		bucketacl.Setup,
		bucketiammember.Setup,
		bucketiampolicy.Setup,
		bucketobject.Setup,
		defaultobjectaccesscontrol.Setup,
		defaultobjectacl.Setup,
		hmackey.Setup,
		insightsreportconfig.Setup,
		managedfolder.Setup,
		managedfolderiammember.Setup,
		notification.Setup,
		objectaccesscontrol.Setup,
		objectacl.Setup,
		agentpool.Setup,
		jobstoragetransfer.Setup,
		locationtagbinding.Setup,
		tagbinding.Setup,
		tagkey.Setup,
		tagvalue.Setup,
		collection.Setup,
		indexvectorsearch.Setup,
		datasetvertexai.Setup,
		featurestore.Setup,
		featurestoreentitytype.Setup,
		reasoningengine.Setup,
		reasoningengineiambinding.Setup,
		reasoningengineiammember.Setup,
		reasoningengineiampolicy.Setup,
		tensorboard.Setup,
		connectorvpcaccess.Setup,
		workflow.Setup,
		serviceagent.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated_monolith creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated_monolith(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		projectsettings.SetupGated,
		accesslevel.SetupGated,
		accesslevelcondition.SetupGated,
		accesspolicy.SetupGated,
		accesspolicyiammember.SetupGated,
		serviceperimeter.SetupGated,
		serviceperimeterresource.SetupGated,
		domain.SetupGated,
		backup.SetupGated,
		cluster.SetupGated,
		instance.SetupGated,
		user.SetupGated,
		addonsconfig.SetupGated,
		endpointattachment.SetupGated,
		envgroup.SetupGated,
		envgroupattachment.SetupGated,
		environment.SetupGated,
		environmentiammember.SetupGated,
		envkeystore.SetupGated,
		envreferences.SetupGated,
		instanceapigee.SetupGated,
		instanceattachment.SetupGated,
		keystoresaliaseskeycertfile.SetupGated,
		nataddress.SetupGated,
		organization.SetupGated,
		syncauthorization.SetupGated,
		targetserver.SetupGated,
		application.SetupGated,
		applicationurldispatchrules.SetupGated,
		firewallrule.SetupGated,
		servicenetworksettings.SetupGated,
		standardappversion.SetupGated,
		registryrepository.SetupGated,
		registryrepositoryiammember.SetupGated,
		backupplan.SetupGated,
		backupplanassociation.SetupGated,
		backupvault.SetupGated,
		appconnection.SetupGated,
		appconnector.SetupGated,
		appgateway.SetupGated,
		analyticshubdataexchange.SetupGated,
		analyticshubdataexchangeiammember.SetupGated,
		analyticshublisting.SetupGated,
		analyticshublistingsubscription.SetupGated,
		connection.SetupGated,
		dataset.SetupGated,
		datasetaccess.SetupGated,
		datasetiambinding.SetupGated,
		datasetiammember.SetupGated,
		datasetiampolicy.SetupGated,
		datatransferconfig.SetupGated,
		job.SetupGated,
		reservation.SetupGated,
		reservationassignment.SetupGated,
		routine.SetupGated,
		table.SetupGated,
		tableiambinding.SetupGated,
		tableiammember.SetupGated,
		tableiampolicy.SetupGated,
		appprofile.SetupGated,
		garbagecollectionpolicy.SetupGated,
		instancebigtable.SetupGated,
		instanceiambinding.SetupGated,
		instanceiammember.SetupGated,
		instanceiampolicy.SetupGated,
		tablebigtable.SetupGated,
		tableiambindingbigtable.SetupGated,
		tableiammemberbigtable.SetupGated,
		tableiampolicybigtable.SetupGated,
		attestor.SetupGated,
		policy.SetupGated,
		certificate.SetupGated,
		certificatemap.SetupGated,
		certificatemapentry.SetupGated,
		dnsauthorization.SetupGated,
		trustconfig.SetupGated,
		idsendpoint.SetupGated,
		trigger.SetupGated,
		workerpool.SetupGated,
		function.SetupGated,
		functioniammember.SetupGated,
		functioncloudfunctions2.SetupGated,
		group.SetupGated,
		groupmembership.SetupGated,
		folder.SetupGated,
		folderiammember.SetupGated,
		organizationiamauditconfig.SetupGated,
		organizationiamcustomrole.SetupGated,
		organizationiammember.SetupGated,
		project.SetupGated,
		projectdefaultserviceaccounts.SetupGated,
		projectiamauditconfig.SetupGated,
		projectiamcustomrole.SetupGated,
		projectiammember.SetupGated,
		projectservice.SetupGated,
		projectusageexportbucket.SetupGated,
		serviceaccount.SetupGated,
		serviceaccountiammember.SetupGated,
		serviceaccountkey.SetupGated,
		servicenetworkingpeereddnsdomain.SetupGated,
		quotapreference.SetupGated,
		domainmapping.SetupGated,
		service.SetupGated,
		serviceiammember.SetupGated,
		v2job.SetupGated,
		v2jobiambinding.SetupGated,
		v2jobiammember.SetupGated,
		v2jobiampolicy.SetupGated,
		v2service.SetupGated,
		jobcloudscheduler.SetupGated,
		queue.SetupGated,
		queueiammember.SetupGated,
		environmentcomposer.SetupGated,
		address.SetupGated,
		attacheddisk.SetupGated,
		autoscaler.SetupGated,
		backendbucket.SetupGated,
		backendbucketsignedurlkey.SetupGated,
		backendservice.SetupGated,
		backendservicesignedurlkey.SetupGated,
		disk.SetupGated,
		diskiammember.SetupGated,
		diskresourcepolicyattachment.SetupGated,
		externalvpngateway.SetupGated,
		firewall.SetupGated,
		firewallpolicy.SetupGated,
		firewallpolicyassociation.SetupGated,
		firewallpolicyrule.SetupGated,
		forwardingrule.SetupGated,
		globaladdress.SetupGated,
		globalforwardingrule.SetupGated,
		globalnetworkendpoint.SetupGated,
		globalnetworkendpointgroup.SetupGated,
		havpngateway.SetupGated,
		healthcheck.SetupGated,
		httphealthcheck.SetupGated,
		httpshealthcheck.SetupGated,
		image.SetupGated,
		imageiammember.SetupGated,
		instancecompute.SetupGated,
		instancefromtemplate.SetupGated,
		instancegroup.SetupGated,
		instancegroupmanager.SetupGated,
		instancegroupnamedport.SetupGated,
		instanceiammembercompute.SetupGated,
		instancetemplate.SetupGated,
		interconnectattachment.SetupGated,
		managedsslcertificate.SetupGated,
		network.SetupGated,
		networkendpoint.SetupGated,
		networkendpointgroup.SetupGated,
		networkfirewallpolicy.SetupGated,
		networkfirewallpolicyassociation.SetupGated,
		networkfirewallpolicyrule.SetupGated,
		networkpeering.SetupGated,
		networkpeeringroutesconfig.SetupGated,
		nodegroup.SetupGated,
		nodetemplate.SetupGated,
		packetmirroring.SetupGated,
		perinstanceconfig.SetupGated,
		projectcloudarmortier.SetupGated,
		projectdefaultnetworktier.SetupGated,
		projectmetadata.SetupGated,
		projectmetadataitem.SetupGated,
		regionautoscaler.SetupGated,
		regionbackendservice.SetupGated,
		regiondisk.SetupGated,
		regiondiskiammember.SetupGated,
		regiondiskresourcepolicyattachment.SetupGated,
		regionhealthcheck.SetupGated,
		regioninstancegroupmanager.SetupGated,
		regionnetworkendpoint.SetupGated,
		regionnetworkendpointgroup.SetupGated,
		regionnetworkfirewallpolicy.SetupGated,
		regionnetworkfirewallpolicyassociation.SetupGated,
		regionperinstanceconfig.SetupGated,
		regionsecuritypolicy.SetupGated,
		regionsslcertificate.SetupGated,
		regionsslpolicy.SetupGated,
		regiontargethttpproxy.SetupGated,
		regiontargethttpsproxy.SetupGated,
		regiontargettcpproxy.SetupGated,
		regionurlmap.SetupGated,
		reservationcompute.SetupGated,
		resourcepolicy.SetupGated,
		route.SetupGated,
		router.SetupGated,
		routerinterface.SetupGated,
		routernat.SetupGated,
		routerpeer.SetupGated,
		securitypolicy.SetupGated,
		serviceattachment.SetupGated,
		sharedvpchostproject.SetupGated,
		sharedvpcserviceproject.SetupGated,
		snapshot.SetupGated,
		snapshotiammember.SetupGated,
		sslcertificate.SetupGated,
		sslpolicy.SetupGated,
		subnetwork.SetupGated,
		subnetworkiammember.SetupGated,
		targetgrpcproxy.SetupGated,
		targethttpproxy.SetupGated,
		targethttpsproxy.SetupGated,
		targetinstance.SetupGated,
		targetpool.SetupGated,
		targetsslproxy.SetupGated,
		targettcpproxy.SetupGated,
		urlmap.SetupGated,
		vpngateway.SetupGated,
		vpntunnel.SetupGated,
		clustercontainer.SetupGated,
		nodepool.SetupGated,
		registry.SetupGated,
		note.SetupGated,
		clustercontainerattached.SetupGated,
		clustercontaineraws.SetupGated,
		nodepoolcontaineraws.SetupGated,
		client.SetupGated,
		clustercontainerazure.SetupGated,
		nodepoolcontainerazure.SetupGated,
		entry.SetupGated,
		entrygroup.SetupGated,
		policytag.SetupGated,
		tag.SetupGated,
		tagtemplate.SetupGated,
		taxonomy.SetupGated,
		jobdataflow.SetupGated,
		instancedatafusion.SetupGated,
		deidentifytemplate.SetupGated,
		inspecttemplate.SetupGated,
		jobtrigger.SetupGated,
		storedinfotype.SetupGated,
		aspecttype.SetupGated,
		asset.SetupGated,
		lake.SetupGated,
		lakeiampolicy.SetupGated,
		zone.SetupGated,
		autoscalingpolicy.SetupGated,
		clusterdataproc.SetupGated,
		jobdataproc.SetupGated,
		metastoreservice.SetupGated,
		workflowtemplate.SetupGated,
		connectionprofile.SetupGated,
		privateconnection.SetupGated,
		stream.SetupGated,
		connectaccountconnector.SetupGated,
		connectconnection.SetupGated,
		connectgitrepositorylink.SetupGated,
		agent.SetupGated,
		entitytype.SetupGated,
		environmentdialogflowcx.SetupGated,
		flow.SetupGated,
		intent.SetupGated,
		page.SetupGated,
		version.SetupGated,
		webhook.SetupGated,
		managedzone.SetupGated,
		managedzoneiammember.SetupGated,
		policydns.SetupGated,
		recordset.SetupGated,
		responsepolicy.SetupGated,
		responsepolicyrule.SetupGated,
		processor.SetupGated,
		contact.SetupGated,
		channel.SetupGated,
		googlechannelconfig.SetupGated,
		triggereventarc.SetupGated,
		backupfilestore.SetupGated,
		instancefilestore.SetupGated,
		snapshotfilestore.SetupGated,
		release.SetupGated,
		ruleset.SetupGated,
		backupschedule.SetupGated,
		database.SetupGated,
		field.SetupGated,
		index.SetupGated,
		coderepositoryindex.SetupGated,
		codetoolssetting.SetupGated,
		datasharingwithgooglesetting.SetupGated,
		geminigcpenablementsetting.SetupGated,
		loggingsetting.SetupGated,
		releasechannelsetting.SetupGated,
		repositorygroup.SetupGated,
		backupbackupplan.SetupGated,
		membership.SetupGated,
		membershipiammember.SetupGated,
		consentstore.SetupGated,
		datasethealthcare.SetupGated,
		datasetiammemberhealthcare.SetupGated,
		denypolicy.SetupGated,
		folderpolicybinding.SetupGated,
		oauthclient.SetupGated,
		oauthclientcredential.SetupGated,
		organizationpolicybinding.SetupGated,
		principalaccessboundarypolicy.SetupGated,
		projectpolicybinding.SetupGated,
		workloadidentitypool.SetupGated,
		workloadidentitypoolprovider.SetupGated,
		appengineserviceiammember.SetupGated,
		appengineversioniammember.SetupGated,
		tunneliammember.SetupGated,
		webbackendserviceiammember.SetupGated,
		webiammember.SetupGated,
		webtypeappengineiammember.SetupGated,
		webtypecomputeiammember.SetupGated,
		config.SetupGated,
		defaultsupportedidpconfig.SetupGated,
		inboundsamlconfig.SetupGated,
		oauthidpconfig.SetupGated,
		tenant.SetupGated,
		tenantdefaultsupportedidpconfig.SetupGated,
		tenantinboundsamlconfig.SetupGated,
		tenantoauthidpconfig.SetupGated,
		cryptokey.SetupGated,
		cryptokeyiammember.SetupGated,
		cryptokeyversion.SetupGated,
		keyring.SetupGated,
		keyringiammember.SetupGated,
		keyringimportjob.SetupGated,
		secretciphertext.SetupGated,
		folderbucketconfig.SetupGated,
		folderexclusion.SetupGated,
		foldersink.SetupGated,
		logview.SetupGated,
		metric.SetupGated,
		projectbucketconfig.SetupGated,
		projectexclusion.SetupGated,
		projectsink.SetupGated,
		acl.SetupGated,
		clustermanagedkafka.SetupGated,
		connectcluster.SetupGated,
		connector.SetupGated,
		topic.SetupGated,
		instancememcache.SetupGated,
		instancememorystore.SetupGated,
		instancedesiredusercreatedendpoints.SetupGated,
		model.SetupGated,
		floorsetting.SetupGated,
		template.SetupGated,
		alertpolicy.SetupGated,
		customservice.SetupGated,
		dashboard.SetupGated,
		groupmonitoring.SetupGated,
		metricdescriptor.SetupGated,
		monitoredproject.SetupGated,
		notificationchannel.SetupGated,
		servicemonitoring.SetupGated,
		slo.SetupGated,
		uptimecheckconfig.SetupGated,
		groupnetworkconnectivity.SetupGated,
		hub.SetupGated,
		internalrange.SetupGated,
		regionalendpoint.SetupGated,
		serviceconnectionpolicy.SetupGated,
		spoke.SetupGated,
		connectivitytest.SetupGated,
		addressgroup.SetupGated,
		backendauthenticationconfig.SetupGated,
		clienttlspolicy.SetupGated,
		dnsthreatdetector.SetupGated,
		gatewaysecuritypolicy.SetupGated,
		gatewaysecuritypolicyrule.SetupGated,
		servertlspolicy.SetupGated,
		tlsinspectionpolicy.SetupGated,
		urllists.SetupGated,
		gateway.SetupGated,
		lbtrafficextension.SetupGated,
		wasmplugin.SetupGated,
		environmentnotebooks.SetupGated,
		instancenotebooks.SetupGated,
		instanceiammembernotebooks.SetupGated,
		runtime.SetupGated,
		runtimeiammember.SetupGated,
		customconstraint.SetupGated,
		policyorgpolicy.SetupGated,
		ospolicyassignment.SetupGated,
		patchdeployment.SetupGated,
		sshpublickey.SetupGated,
		capool.SetupGated,
		capooliammember.SetupGated,
		certificateprivateca.SetupGated,
		certificateauthority.SetupGated,
		certificatetemplate.SetupGated,
		certificatetemplateiammember.SetupGated,
		providerconfig.SetupGated,
		litereservation.SetupGated,
		litesubscription.SetupGated,
		litetopic.SetupGated,
		schema.SetupGated,
		subscription.SetupGated,
		subscriptioniammember.SetupGated,
		topicpubsub.SetupGated,
		topiciammember.SetupGated,
		clusterredis.SetupGated,
		clusterusercreatedconnections.SetupGated,
		instanceredis.SetupGated,
		secret.SetupGated,
		secretiammember.SetupGated,
		secretversion.SetupGated,
		connectionservicenetworking.SetupGated,
		repository.SetupGated,
		repositoryiammember.SetupGated,
		backupschedulespanner.SetupGated,
		databasespanner.SetupGated,
		databaseiammember.SetupGated,
		instancespanner.SetupGated,
		instanceiammemberspanner.SetupGated,
		databasesql.SetupGated,
		databaseinstance.SetupGated,
		sourcerepresentationinstance.SetupGated,
		sslcert.SetupGated,
		usersql.SetupGated,
		bucket.SetupGated,
		bucketaccesscontrol.SetupGated,
		bucketacl.SetupGated,
		bucketiammember.SetupGated,
		bucketiampolicy.SetupGated,
		bucketobject.SetupGated,
		defaultobjectaccesscontrol.SetupGated,
		defaultobjectacl.SetupGated,
		hmackey.SetupGated,
		insightsreportconfig.SetupGated,
		managedfolder.SetupGated,
		managedfolderiammember.SetupGated,
		notification.SetupGated,
		objectaccesscontrol.SetupGated,
		objectacl.SetupGated,
		agentpool.SetupGated,
		jobstoragetransfer.SetupGated,
		locationtagbinding.SetupGated,
		tagbinding.SetupGated,
		tagkey.SetupGated,
		tagvalue.SetupGated,
		collection.SetupGated,
		indexvectorsearch.SetupGated,
		datasetvertexai.SetupGated,
		featurestore.SetupGated,
		featurestoreentitytype.SetupGated,
		reasoningengine.SetupGated,
		reasoningengineiambinding.SetupGated,
		reasoningengineiammember.SetupGated,
		reasoningengineiampolicy.SetupGated,
		tensorboard.SetupGated,
		connectorvpcaccess.SetupGated,
		workflow.SetupGated,
		serviceagent.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager_monolith registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager_monolith(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		projectsettings.SetupWebhookWithManager,
		accesslevel.SetupWebhookWithManager,
		accesslevelcondition.SetupWebhookWithManager,
		accesspolicy.SetupWebhookWithManager,
		accesspolicyiammember.SetupWebhookWithManager,
		serviceperimeter.SetupWebhookWithManager,
		serviceperimeterresource.SetupWebhookWithManager,
		domain.SetupWebhookWithManager,
		backup.SetupWebhookWithManager,
		cluster.SetupWebhookWithManager,
		instance.SetupWebhookWithManager,
		user.SetupWebhookWithManager,
		addonsconfig.SetupWebhookWithManager,
		endpointattachment.SetupWebhookWithManager,
		envgroup.SetupWebhookWithManager,
		envgroupattachment.SetupWebhookWithManager,
		environment.SetupWebhookWithManager,
		environmentiammember.SetupWebhookWithManager,
		envkeystore.SetupWebhookWithManager,
		envreferences.SetupWebhookWithManager,
		instanceapigee.SetupWebhookWithManager,
		instanceattachment.SetupWebhookWithManager,
		keystoresaliaseskeycertfile.SetupWebhookWithManager,
		nataddress.SetupWebhookWithManager,
		organization.SetupWebhookWithManager,
		syncauthorization.SetupWebhookWithManager,
		targetserver.SetupWebhookWithManager,
		application.SetupWebhookWithManager,
		applicationurldispatchrules.SetupWebhookWithManager,
		firewallrule.SetupWebhookWithManager,
		servicenetworksettings.SetupWebhookWithManager,
		standardappversion.SetupWebhookWithManager,
		registryrepository.SetupWebhookWithManager,
		registryrepositoryiammember.SetupWebhookWithManager,
		backupplan.SetupWebhookWithManager,
		backupplanassociation.SetupWebhookWithManager,
		backupvault.SetupWebhookWithManager,
		appconnection.SetupWebhookWithManager,
		appconnector.SetupWebhookWithManager,
		appgateway.SetupWebhookWithManager,
		analyticshubdataexchange.SetupWebhookWithManager,
		analyticshubdataexchangeiammember.SetupWebhookWithManager,
		analyticshublisting.SetupWebhookWithManager,
		analyticshublistingsubscription.SetupWebhookWithManager,
		connection.SetupWebhookWithManager,
		dataset.SetupWebhookWithManager,
		datasetaccess.SetupWebhookWithManager,
		datasetiambinding.SetupWebhookWithManager,
		datasetiammember.SetupWebhookWithManager,
		datasetiampolicy.SetupWebhookWithManager,
		datatransferconfig.SetupWebhookWithManager,
		job.SetupWebhookWithManager,
		reservation.SetupWebhookWithManager,
		reservationassignment.SetupWebhookWithManager,
		routine.SetupWebhookWithManager,
		table.SetupWebhookWithManager,
		tableiambinding.SetupWebhookWithManager,
		tableiammember.SetupWebhookWithManager,
		tableiampolicy.SetupWebhookWithManager,
		appprofile.SetupWebhookWithManager,
		garbagecollectionpolicy.SetupWebhookWithManager,
		instancebigtable.SetupWebhookWithManager,
		instanceiambinding.SetupWebhookWithManager,
		instanceiammember.SetupWebhookWithManager,
		instanceiampolicy.SetupWebhookWithManager,
		tablebigtable.SetupWebhookWithManager,
		tableiambindingbigtable.SetupWebhookWithManager,
		tableiammemberbigtable.SetupWebhookWithManager,
		tableiampolicybigtable.SetupWebhookWithManager,
		attestor.SetupWebhookWithManager,
		policy.SetupWebhookWithManager,
		certificate.SetupWebhookWithManager,
		certificatemap.SetupWebhookWithManager,
		certificatemapentry.SetupWebhookWithManager,
		dnsauthorization.SetupWebhookWithManager,
		trustconfig.SetupWebhookWithManager,
		idsendpoint.SetupWebhookWithManager,
		trigger.SetupWebhookWithManager,
		workerpool.SetupWebhookWithManager,
		function.SetupWebhookWithManager,
		functioniammember.SetupWebhookWithManager,
		functioncloudfunctions2.SetupWebhookWithManager,
		group.SetupWebhookWithManager,
		groupmembership.SetupWebhookWithManager,
		folder.SetupWebhookWithManager,
		folderiammember.SetupWebhookWithManager,
		organizationiamauditconfig.SetupWebhookWithManager,
		organizationiamcustomrole.SetupWebhookWithManager,
		organizationiammember.SetupWebhookWithManager,
		project.SetupWebhookWithManager,
		projectdefaultserviceaccounts.SetupWebhookWithManager,
		projectiamauditconfig.SetupWebhookWithManager,
		projectiamcustomrole.SetupWebhookWithManager,
		projectiammember.SetupWebhookWithManager,
		projectservice.SetupWebhookWithManager,
		projectusageexportbucket.SetupWebhookWithManager,
		serviceaccount.SetupWebhookWithManager,
		serviceaccountiammember.SetupWebhookWithManager,
		serviceaccountkey.SetupWebhookWithManager,
		servicenetworkingpeereddnsdomain.SetupWebhookWithManager,
		quotapreference.SetupWebhookWithManager,
		domainmapping.SetupWebhookWithManager,
		service.SetupWebhookWithManager,
		serviceiammember.SetupWebhookWithManager,
		v2job.SetupWebhookWithManager,
		v2jobiambinding.SetupWebhookWithManager,
		v2jobiammember.SetupWebhookWithManager,
		v2jobiampolicy.SetupWebhookWithManager,
		v2service.SetupWebhookWithManager,
		jobcloudscheduler.SetupWebhookWithManager,
		queue.SetupWebhookWithManager,
		queueiammember.SetupWebhookWithManager,
		environmentcomposer.SetupWebhookWithManager,
		address.SetupWebhookWithManager,
		attacheddisk.SetupWebhookWithManager,
		autoscaler.SetupWebhookWithManager,
		backendbucket.SetupWebhookWithManager,
		backendbucketsignedurlkey.SetupWebhookWithManager,
		backendservice.SetupWebhookWithManager,
		backendservicesignedurlkey.SetupWebhookWithManager,
		disk.SetupWebhookWithManager,
		diskiammember.SetupWebhookWithManager,
		diskresourcepolicyattachment.SetupWebhookWithManager,
		externalvpngateway.SetupWebhookWithManager,
		firewall.SetupWebhookWithManager,
		firewallpolicy.SetupWebhookWithManager,
		firewallpolicyassociation.SetupWebhookWithManager,
		firewallpolicyrule.SetupWebhookWithManager,
		forwardingrule.SetupWebhookWithManager,
		globaladdress.SetupWebhookWithManager,
		globalforwardingrule.SetupWebhookWithManager,
		globalnetworkendpoint.SetupWebhookWithManager,
		globalnetworkendpointgroup.SetupWebhookWithManager,
		havpngateway.SetupWebhookWithManager,
		healthcheck.SetupWebhookWithManager,
		httphealthcheck.SetupWebhookWithManager,
		httpshealthcheck.SetupWebhookWithManager,
		image.SetupWebhookWithManager,
		imageiammember.SetupWebhookWithManager,
		instancecompute.SetupWebhookWithManager,
		instancefromtemplate.SetupWebhookWithManager,
		instancegroup.SetupWebhookWithManager,
		instancegroupmanager.SetupWebhookWithManager,
		instancegroupnamedport.SetupWebhookWithManager,
		instanceiammembercompute.SetupWebhookWithManager,
		instancetemplate.SetupWebhookWithManager,
		interconnectattachment.SetupWebhookWithManager,
		managedsslcertificate.SetupWebhookWithManager,
		network.SetupWebhookWithManager,
		networkendpoint.SetupWebhookWithManager,
		networkendpointgroup.SetupWebhookWithManager,
		networkfirewallpolicy.SetupWebhookWithManager,
		networkfirewallpolicyassociation.SetupWebhookWithManager,
		networkfirewallpolicyrule.SetupWebhookWithManager,
		networkpeering.SetupWebhookWithManager,
		networkpeeringroutesconfig.SetupWebhookWithManager,
		nodegroup.SetupWebhookWithManager,
		nodetemplate.SetupWebhookWithManager,
		packetmirroring.SetupWebhookWithManager,
		perinstanceconfig.SetupWebhookWithManager,
		projectcloudarmortier.SetupWebhookWithManager,
		projectdefaultnetworktier.SetupWebhookWithManager,
		projectmetadata.SetupWebhookWithManager,
		projectmetadataitem.SetupWebhookWithManager,
		regionautoscaler.SetupWebhookWithManager,
		regionbackendservice.SetupWebhookWithManager,
		regiondisk.SetupWebhookWithManager,
		regiondiskiammember.SetupWebhookWithManager,
		regiondiskresourcepolicyattachment.SetupWebhookWithManager,
		regionhealthcheck.SetupWebhookWithManager,
		regioninstancegroupmanager.SetupWebhookWithManager,
		regionnetworkendpoint.SetupWebhookWithManager,
		regionnetworkendpointgroup.SetupWebhookWithManager,
		regionnetworkfirewallpolicy.SetupWebhookWithManager,
		regionnetworkfirewallpolicyassociation.SetupWebhookWithManager,
		regionperinstanceconfig.SetupWebhookWithManager,
		regionsecuritypolicy.SetupWebhookWithManager,
		regionsslcertificate.SetupWebhookWithManager,
		regionsslpolicy.SetupWebhookWithManager,
		regiontargethttpproxy.SetupWebhookWithManager,
		regiontargethttpsproxy.SetupWebhookWithManager,
		regiontargettcpproxy.SetupWebhookWithManager,
		regionurlmap.SetupWebhookWithManager,
		reservationcompute.SetupWebhookWithManager,
		resourcepolicy.SetupWebhookWithManager,
		route.SetupWebhookWithManager,
		router.SetupWebhookWithManager,
		routerinterface.SetupWebhookWithManager,
		routernat.SetupWebhookWithManager,
		routerpeer.SetupWebhookWithManager,
		securitypolicy.SetupWebhookWithManager,
		serviceattachment.SetupWebhookWithManager,
		sharedvpchostproject.SetupWebhookWithManager,
		sharedvpcserviceproject.SetupWebhookWithManager,
		snapshot.SetupWebhookWithManager,
		snapshotiammember.SetupWebhookWithManager,
		sslcertificate.SetupWebhookWithManager,
		sslpolicy.SetupWebhookWithManager,
		subnetwork.SetupWebhookWithManager,
		subnetworkiammember.SetupWebhookWithManager,
		targetgrpcproxy.SetupWebhookWithManager,
		targethttpproxy.SetupWebhookWithManager,
		targethttpsproxy.SetupWebhookWithManager,
		targetinstance.SetupWebhookWithManager,
		targetpool.SetupWebhookWithManager,
		targetsslproxy.SetupWebhookWithManager,
		targettcpproxy.SetupWebhookWithManager,
		urlmap.SetupWebhookWithManager,
		vpngateway.SetupWebhookWithManager,
		vpntunnel.SetupWebhookWithManager,
		clustercontainer.SetupWebhookWithManager,
		nodepool.SetupWebhookWithManager,
		registry.SetupWebhookWithManager,
		note.SetupWebhookWithManager,
		clustercontainerattached.SetupWebhookWithManager,
		clustercontaineraws.SetupWebhookWithManager,
		nodepoolcontaineraws.SetupWebhookWithManager,
		client.SetupWebhookWithManager,
		clustercontainerazure.SetupWebhookWithManager,
		nodepoolcontainerazure.SetupWebhookWithManager,
		entry.SetupWebhookWithManager,
		entrygroup.SetupWebhookWithManager,
		policytag.SetupWebhookWithManager,
		tag.SetupWebhookWithManager,
		tagtemplate.SetupWebhookWithManager,
		taxonomy.SetupWebhookWithManager,
		jobdataflow.SetupWebhookWithManager,
		instancedatafusion.SetupWebhookWithManager,
		deidentifytemplate.SetupWebhookWithManager,
		inspecttemplate.SetupWebhookWithManager,
		jobtrigger.SetupWebhookWithManager,
		storedinfotype.SetupWebhookWithManager,
		aspecttype.SetupWebhookWithManager,
		asset.SetupWebhookWithManager,
		lake.SetupWebhookWithManager,
		lakeiampolicy.SetupWebhookWithManager,
		zone.SetupWebhookWithManager,
		autoscalingpolicy.SetupWebhookWithManager,
		clusterdataproc.SetupWebhookWithManager,
		jobdataproc.SetupWebhookWithManager,
		metastoreservice.SetupWebhookWithManager,
		workflowtemplate.SetupWebhookWithManager,
		connectionprofile.SetupWebhookWithManager,
		privateconnection.SetupWebhookWithManager,
		stream.SetupWebhookWithManager,
		connectaccountconnector.SetupWebhookWithManager,
		connectconnection.SetupWebhookWithManager,
		connectgitrepositorylink.SetupWebhookWithManager,
		agent.SetupWebhookWithManager,
		entitytype.SetupWebhookWithManager,
		environmentdialogflowcx.SetupWebhookWithManager,
		flow.SetupWebhookWithManager,
		intent.SetupWebhookWithManager,
		page.SetupWebhookWithManager,
		version.SetupWebhookWithManager,
		webhook.SetupWebhookWithManager,
		managedzone.SetupWebhookWithManager,
		managedzoneiammember.SetupWebhookWithManager,
		policydns.SetupWebhookWithManager,
		recordset.SetupWebhookWithManager,
		responsepolicy.SetupWebhookWithManager,
		responsepolicyrule.SetupWebhookWithManager,
		processor.SetupWebhookWithManager,
		contact.SetupWebhookWithManager,
		channel.SetupWebhookWithManager,
		googlechannelconfig.SetupWebhookWithManager,
		triggereventarc.SetupWebhookWithManager,
		backupfilestore.SetupWebhookWithManager,
		instancefilestore.SetupWebhookWithManager,
		snapshotfilestore.SetupWebhookWithManager,
		release.SetupWebhookWithManager,
		ruleset.SetupWebhookWithManager,
		backupschedule.SetupWebhookWithManager,
		database.SetupWebhookWithManager,
		field.SetupWebhookWithManager,
		index.SetupWebhookWithManager,
		coderepositoryindex.SetupWebhookWithManager,
		codetoolssetting.SetupWebhookWithManager,
		datasharingwithgooglesetting.SetupWebhookWithManager,
		geminigcpenablementsetting.SetupWebhookWithManager,
		loggingsetting.SetupWebhookWithManager,
		releasechannelsetting.SetupWebhookWithManager,
		repositorygroup.SetupWebhookWithManager,
		backupbackupplan.SetupWebhookWithManager,
		membership.SetupWebhookWithManager,
		membershipiammember.SetupWebhookWithManager,
		consentstore.SetupWebhookWithManager,
		datasethealthcare.SetupWebhookWithManager,
		datasetiammemberhealthcare.SetupWebhookWithManager,
		denypolicy.SetupWebhookWithManager,
		folderpolicybinding.SetupWebhookWithManager,
		oauthclient.SetupWebhookWithManager,
		oauthclientcredential.SetupWebhookWithManager,
		organizationpolicybinding.SetupWebhookWithManager,
		principalaccessboundarypolicy.SetupWebhookWithManager,
		projectpolicybinding.SetupWebhookWithManager,
		workloadidentitypool.SetupWebhookWithManager,
		workloadidentitypoolprovider.SetupWebhookWithManager,
		appengineserviceiammember.SetupWebhookWithManager,
		appengineversioniammember.SetupWebhookWithManager,
		tunneliammember.SetupWebhookWithManager,
		webbackendserviceiammember.SetupWebhookWithManager,
		webiammember.SetupWebhookWithManager,
		webtypeappengineiammember.SetupWebhookWithManager,
		webtypecomputeiammember.SetupWebhookWithManager,
		config.SetupWebhookWithManager,
		defaultsupportedidpconfig.SetupWebhookWithManager,
		inboundsamlconfig.SetupWebhookWithManager,
		oauthidpconfig.SetupWebhookWithManager,
		tenant.SetupWebhookWithManager,
		tenantdefaultsupportedidpconfig.SetupWebhookWithManager,
		tenantinboundsamlconfig.SetupWebhookWithManager,
		tenantoauthidpconfig.SetupWebhookWithManager,
		cryptokey.SetupWebhookWithManager,
		cryptokeyiammember.SetupWebhookWithManager,
		cryptokeyversion.SetupWebhookWithManager,
		keyring.SetupWebhookWithManager,
		keyringiammember.SetupWebhookWithManager,
		keyringimportjob.SetupWebhookWithManager,
		secretciphertext.SetupWebhookWithManager,
		folderbucketconfig.SetupWebhookWithManager,
		folderexclusion.SetupWebhookWithManager,
		foldersink.SetupWebhookWithManager,
		logview.SetupWebhookWithManager,
		metric.SetupWebhookWithManager,
		projectbucketconfig.SetupWebhookWithManager,
		projectexclusion.SetupWebhookWithManager,
		projectsink.SetupWebhookWithManager,
		acl.SetupWebhookWithManager,
		clustermanagedkafka.SetupWebhookWithManager,
		connectcluster.SetupWebhookWithManager,
		connector.SetupWebhookWithManager,
		topic.SetupWebhookWithManager,
		instancememcache.SetupWebhookWithManager,
		instancememorystore.SetupWebhookWithManager,
		instancedesiredusercreatedendpoints.SetupWebhookWithManager,
		model.SetupWebhookWithManager,
		floorsetting.SetupWebhookWithManager,
		template.SetupWebhookWithManager,
		alertpolicy.SetupWebhookWithManager,
		customservice.SetupWebhookWithManager,
		dashboard.SetupWebhookWithManager,
		groupmonitoring.SetupWebhookWithManager,
		metricdescriptor.SetupWebhookWithManager,
		monitoredproject.SetupWebhookWithManager,
		notificationchannel.SetupWebhookWithManager,
		servicemonitoring.SetupWebhookWithManager,
		slo.SetupWebhookWithManager,
		uptimecheckconfig.SetupWebhookWithManager,
		groupnetworkconnectivity.SetupWebhookWithManager,
		hub.SetupWebhookWithManager,
		internalrange.SetupWebhookWithManager,
		regionalendpoint.SetupWebhookWithManager,
		serviceconnectionpolicy.SetupWebhookWithManager,
		spoke.SetupWebhookWithManager,
		connectivitytest.SetupWebhookWithManager,
		addressgroup.SetupWebhookWithManager,
		backendauthenticationconfig.SetupWebhookWithManager,
		clienttlspolicy.SetupWebhookWithManager,
		dnsthreatdetector.SetupWebhookWithManager,
		gatewaysecuritypolicy.SetupWebhookWithManager,
		gatewaysecuritypolicyrule.SetupWebhookWithManager,
		servertlspolicy.SetupWebhookWithManager,
		tlsinspectionpolicy.SetupWebhookWithManager,
		urllists.SetupWebhookWithManager,
		gateway.SetupWebhookWithManager,
		lbtrafficextension.SetupWebhookWithManager,
		wasmplugin.SetupWebhookWithManager,
		environmentnotebooks.SetupWebhookWithManager,
		instancenotebooks.SetupWebhookWithManager,
		instanceiammembernotebooks.SetupWebhookWithManager,
		runtime.SetupWebhookWithManager,
		runtimeiammember.SetupWebhookWithManager,
		customconstraint.SetupWebhookWithManager,
		policyorgpolicy.SetupWebhookWithManager,
		ospolicyassignment.SetupWebhookWithManager,
		patchdeployment.SetupWebhookWithManager,
		sshpublickey.SetupWebhookWithManager,
		capool.SetupWebhookWithManager,
		capooliammember.SetupWebhookWithManager,
		certificateprivateca.SetupWebhookWithManager,
		certificateauthority.SetupWebhookWithManager,
		certificatetemplate.SetupWebhookWithManager,
		certificatetemplateiammember.SetupWebhookWithManager,
		providerconfig.SetupWebhookWithManager,
		litereservation.SetupWebhookWithManager,
		litesubscription.SetupWebhookWithManager,
		litetopic.SetupWebhookWithManager,
		schema.SetupWebhookWithManager,
		subscription.SetupWebhookWithManager,
		subscriptioniammember.SetupWebhookWithManager,
		topicpubsub.SetupWebhookWithManager,
		topiciammember.SetupWebhookWithManager,
		clusterredis.SetupWebhookWithManager,
		clusterusercreatedconnections.SetupWebhookWithManager,
		instanceredis.SetupWebhookWithManager,
		secret.SetupWebhookWithManager,
		secretiammember.SetupWebhookWithManager,
		secretversion.SetupWebhookWithManager,
		connectionservicenetworking.SetupWebhookWithManager,
		repository.SetupWebhookWithManager,
		repositoryiammember.SetupWebhookWithManager,
		backupschedulespanner.SetupWebhookWithManager,
		databasespanner.SetupWebhookWithManager,
		databaseiammember.SetupWebhookWithManager,
		instancespanner.SetupWebhookWithManager,
		instanceiammemberspanner.SetupWebhookWithManager,
		databasesql.SetupWebhookWithManager,
		databaseinstance.SetupWebhookWithManager,
		sourcerepresentationinstance.SetupWebhookWithManager,
		sslcert.SetupWebhookWithManager,
		usersql.SetupWebhookWithManager,
		bucket.SetupWebhookWithManager,
		bucketaccesscontrol.SetupWebhookWithManager,
		bucketacl.SetupWebhookWithManager,
		bucketiammember.SetupWebhookWithManager,
		bucketiampolicy.SetupWebhookWithManager,
		bucketobject.SetupWebhookWithManager,
		defaultobjectaccesscontrol.SetupWebhookWithManager,
		defaultobjectacl.SetupWebhookWithManager,
		hmackey.SetupWebhookWithManager,
		insightsreportconfig.SetupWebhookWithManager,
		managedfolder.SetupWebhookWithManager,
		managedfolderiammember.SetupWebhookWithManager,
		notification.SetupWebhookWithManager,
		objectaccesscontrol.SetupWebhookWithManager,
		objectacl.SetupWebhookWithManager,
		agentpool.SetupWebhookWithManager,
		jobstoragetransfer.SetupWebhookWithManager,
		locationtagbinding.SetupWebhookWithManager,
		tagbinding.SetupWebhookWithManager,
		tagkey.SetupWebhookWithManager,
		tagvalue.SetupWebhookWithManager,
		collection.SetupWebhookWithManager,
		indexvectorsearch.SetupWebhookWithManager,
		datasetvertexai.SetupWebhookWithManager,
		featurestore.SetupWebhookWithManager,
		featurestoreentitytype.SetupWebhookWithManager,
		reasoningengine.SetupWebhookWithManager,
		reasoningengineiambinding.SetupWebhookWithManager,
		reasoningengineiammember.SetupWebhookWithManager,
		reasoningengineiampolicy.SetupWebhookWithManager,
		tensorboard.SetupWebhookWithManager,
		connectorvpcaccess.SetupWebhookWithManager,
		workflow.SetupWebhookWithManager,
		serviceagent.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
